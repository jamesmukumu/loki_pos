package reports

import (
	"app/models"
	"app/stock"
	"context"
	"encoding/json"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

func Project(ctx context.Context, event models.InventoryOutbox) error {
	var payload struct {
		BranchID  int64 `json:"branch_id,string"`
		JournalID int64 `json:"journal_id,string"`
	}
	if err := json.Unmarshal([]byte(event.Payload), &payload); err != nil {
		return err
	}
	if payload.JournalID == 0 {
		return nil
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[models.Business]().WhereEq("id", event.BusinessID).LockForUpdate().First(ctx); err != nil {
			return err
		}
		_, created, err := model.FirstOrCreate[models.ConsumedEvent](ctx, db.Values{"business_id": event.BusinessID, "event_id": event.ID, "consumer": "reports.daily.v1"}, db.Values{})
		if err != nil || !created {
			return err
		}
		journal, err := model.Query[models.StockJournal]().WhereEq("business_id", event.BusinessID).WhereEq("id", payload.JournalID).First(ctx)
		if err != nil {
			return err
		}
		type variant struct{ VariantID int64 }
		changed, err := db.Table("stock_entries").WhereEq("business_id", event.BusinessID).WhereEq("journal_id", journal.ID).GroupBy("variant_id").Select("variant_id").Get[variant](ctx)
		if err != nil {
			return err
		}
		ids := []int64{}
		for _, v := range changed {
			ids = append(ids, v.VariantID)
		}
		if err := rebuildDay(ctx, event.BusinessID, payload.BranchID, journal.BusinessDate, ids); err != nil {
			return err
		}
		type branch struct{ BranchID int64 }
		branches, err := db.Table("landed_cost_allocations as a").Join("landed_cost_corrections as c", "c.id", "=", "a.correction_id").WhereEq("a.business_id", event.BusinessID).WhereEq("c.document_id", journal.DocumentID).GroupBy("a.branch_id").Select("a.branch_id").Get[branch](ctx)
		if err != nil {
			return err
		}
		for _, b := range branches {
			if b.BranchID != payload.BranchID {
				if err := rebuildDay(ctx, event.BusinessID, b.BranchID, journal.BusinessDate, ids); err != nil {
					return err
				}
			}
		}
		return nil
	})
}
func RebuildDay(ctx context.Context, businessID, branchID int64, day string) error {
	return rebuildDay(ctx, businessID, branchID, day, nil)
}
func rebuildDay(ctx context.Context, businessID, branchID int64, day string, variantIDs []int64) error {
	type total struct {
		VariantID int64
		Quantity  numeric.Decimal
		Value     numeric.Decimal
	}
	query := db.Table("stock_entries as e").Join("stock_journals as j", "j.id", "=", "e.journal_id").WhereEq("e.business_id", businessID).WhereEq("j.business_id", businessID).WhereEq("e.branch_id", branchID).Where("j.business_date", "<=", day).GroupBy("e.variant_id").Select("e.variant_id").SelectRaw("SUM(e.quantity) AS quantity, SUM(e.value) AS value")
	if len(variantIDs) > 0 {
		query = query.WhereIn("e.variant_id", variantIDs)
	}
	values, err := query.Get[total](ctx)
	if err != nil {
		return err
	}
	for _, v := range values {
		fact, _, err := model.FirstOrCreate[models.DailyFact](ctx, db.Values{"business_id": businessID, "branch_id": branchID, "variant_id": v.VariantID, "business_date": day}, db.Values{"id": stock.NewID(ctx)})
		if err != nil {
			return err
		}
		fact.OwnedValue = v.Value
		type commercial struct {
			Quantity numeric.Decimal
			NetMinor int64
			Value    numeric.Decimal
		}
		sold, err := db.Table("sale_fulfillments as f").Join("stock_document_lines as l", "l.id", "=", "f.stock_line_id").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("f.business_id", businessID).WhereEq("d.business_id", businessID).WhereEq("d.branch_id", branchID).WhereEq("d.business_date", day).WhereEq("l.variant_id", v.VariantID).SelectRaw("COALESCE(SUM(f.quantity),0) AS quantity, COALESCE(SUM(f.net_minor),0) AS net_minor, COALESCE(SUM(f.value),0) AS value").First[commercial](ctx)
		if err != nil {
			return err
		}
		returned, err := db.Table("sale_returns as r").Join("stock_document_lines as l", "l.id", "=", "r.stock_line_id").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("r.business_id", businessID).WhereEq("d.business_id", businessID).WhereEq("d.branch_id", branchID).WhereEq("d.business_date", day).WhereEq("l.variant_id", v.VariantID).SelectRaw("COALESCE(SUM(r.quantity),0) AS quantity, COALESCE(SUM(r.net_minor),0) AS net_minor, COALESCE(SUM(r.value),0) AS value").First[commercial](ctx)
		if err != nil {
			return err
		}
		fact.NetUnits = sold.Quantity.Sub(returned.Quantity)
		fact.NetRevenueMinor = sold.NetMinor - returned.NetMinor
		type amount struct{ Value numeric.Decimal }
		corrections, err := db.Table("landed_cost_allocations").WhereEq("business_id", businessID).WhereEq("branch_id", branchID).WhereEq("variant_id", v.VariantID).WhereEq("business_date", day).WhereEq("kind", "sale").SelectRaw("COALESCE(SUM(value),0) AS value").First[amount](ctx)
		if err != nil {
			return err
		}
		fact.COGS = sold.Value.Sub(returned.Value).Add(corrections.Value)
		if err := model.Save(ctx, &fact); err != nil {
			return err
		}
	}
	return nil
}
