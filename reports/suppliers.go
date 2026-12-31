package reports

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"time"
)

func suppliers(ctx context.Context, a models.WorkspaceAccess, f Filters) ([]map[string]string, error) {
	type order struct {
		ID           int64
		SupplierID   int64
		Name         string
		Quantity     numeric.Decimal
		ExpectedOn   string
		DocumentDate string
		UnitCost     numeric.Decimal
		LeadTimeDays int64
	}
	orders, err := db.Table("stock_documents as d").Join("stock_document_lines as l", "l.document_id", "=", "d.id").Join("suppliers as s", "s.id", "=", "d.supplier_id").WhereEq("d.business_id", a.Business.ID).WhereEq("l.business_id", a.Business.ID).WhereEq("d.branch_id", f.BranchID).WhereEq("d.kind", "purchase_order").WhereIn("d.status", []string{"issued", "partially_received", "received", "closed"}).Where("d.document_date", ">=", f.From).Where("d.document_date", "<=", f.To).WhereEqIf(f.SupplierID != 0, "d.supplier_id", f.SupplierID).WhereEqIf(f.VariantID != 0, "l.variant_id", f.VariantID).OrderBy("d.id").OrderBy("l.id").Select("l.id", "d.supplier_id", "s.name", "l.quantity", "d.expected_on", "d.document_date", "l.unit_cost").Get[order](ctx)
	if err != nil {
		return nil, err
	}
	type receipt struct {
		SourceLineID int64
		Accepted     numeric.Decimal
		Quarantined  numeric.Decimal
		Rejected     numeric.Decimal
		DocumentDate string
		UnitCost     numeric.Decimal
	}
	receipts, err := db.Table("stock_document_lines as l").Join("stock_documents as d", "d.id", "=", "l.document_id").WhereEq("l.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("d.branch_id", f.BranchID).WhereEq("d.kind", "goods_receipt").WhereEq("d.status", "posted").Where("d.document_date", "<=", f.To).OrderBy("d.document_date").OrderBy("l.id").Select("l.source_line_id", "l.accepted", "l.quarantined", "l.rejected", "d.document_date", "l.unit_cost").Get[receipt](ctx)
	if err != nil {
		return nil, err
	}
	byLine := map[int64][]receipt{}
	for _, r := range receipts {
		byLine[r.SourceLineID] = append(byLine[r.SourceLineID], r)
	}
	rows := []map[string]string{}
	for _, o := range orders {
		accepted, quarantine, rejected := numeric.Decimal{}, numeric.Decimal{}, numeric.Decimal{}
		onTime, dated, totalDays := int64(0), int64(0), int64(0)
		lastCost := o.UnitCost
		for _, r := range byLine[o.ID] {
			accepted = accepted.Add(r.Accepted)
			quarantine = quarantine.Add(r.Quarantined)
			rejected = rejected.Add(r.Rejected)
			lastCost = r.UnitCost
			if o.ExpectedOn != "" {
				dated++
				if r.DocumentDate <= o.ExpectedOn {
					onTime++
				}
			}
			start, e1 := time.Parse("2006-01-02", o.DocumentDate)
			end, e2 := time.Parse("2006-01-02", r.DocumentDate)
			if e1 == nil && e2 == nil {
				totalDays += int64(end.Sub(start).Hours() / 24)
			}
		}
		fill := "N/A"
		if o.Quantity.Sign() > 0 {
			fill = accepted.Div(o.Quantity, 6).String()
		}
		timeliness := "N/A"
		if dated > 0 {
			timeliness = numeric.FromInt(onTime).Div(numeric.FromInt(dated), 6).String()
		}
		lead := "N/A"
		if len(byLine[o.ID]) > 0 {
			lead = numeric.FromInt(totalDays).Div(numeric.FromInt(int64(len(byLine[o.ID]))), 2).String()
		}
		row := map[string]string{"supplier_id": stock.Ref(o.SupplierID), "name": o.Name, "order_line_id": stock.Ref(o.ID), "ordered": o.Quantity.String(), "accepted": accepted.String(), "quarantined": quarantine.String(), "rejected": rejected.String(), "fill_rate": fill, "on_time_receipt_rate": timeliness, "average_lead_days": lead, "expected_on": o.ExpectedOn, "ordered_on": o.DocumentDate}
		if lead != "N/A" && o.ExpectedOn != "" {
			expected, e1 := time.Parse("2006-01-02", o.ExpectedOn)
			ordered, e2 := time.Parse("2006-01-02", o.DocumentDate)
			if e1 == nil && e2 == nil {
				row["lead_time_variance_days"] = numeric.MustParse(lead).Sub(numeric.FromInt(int64(expected.Sub(ordered).Hours() / 24))).String()
			}
		}
		if a.Can("inventory.cost.view", f.BranchID) {
			row["order_unit_cost"] = o.UnitCost.String()
			row["latest_receipt_cost"] = lastCost.String()
			row["cost_change"] = lastCost.Sub(o.UnitCost).String()
		}
		rows = append(rows, row)
	}
	return rows, nil
}
