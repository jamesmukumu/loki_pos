package reports

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
	"time"
)

func transitAging(ctx context.Context, a models.WorkspaceAccess, f Filters) ([]map[string]string, error) {
	type item struct {
		ID                  int64
		SourceBranchID      int64
		DestinationBranchID int64
		TransferID          int64
		SKU                 string
		Quantity            numeric.Decimal
		Value               numeric.Decimal
		DispatchedAt        time.Time
	}
	items, err := db.Table("stock_allocations as a").Join("stock_document_lines as l", "l.id", "=", "a.document_line_id").Join("stock_documents as d", "d.id", "=", "l.document_id").Join("stock_documents as t", "t.id", "=", "d.parent_id").WhereEq("a.business_id", a.Business.ID).WhereEq("d.business_id", a.Business.ID).WhereEq("t.business_id", a.Business.ID).WhereRaw("(t.branch_id=? OR t.destination_branch_id=?)", f.BranchID, f.BranchID).WhereRaw("a.quantity>a.received+a.lost").WhereEqIf(f.VariantID != 0, "l.variant_id", f.VariantID).OrderBy("d.posted_at").OrderBy("a.id").Select("a.id", "t.branch_id as source_branch_id", "t.destination_branch_id", "t.id as transfer_id", "l.sku", "d.posted_at as dispatched_at").SelectRaw("a.quantity-a.received-a.lost AS quantity, a.value-a.received_value-a.lost_value AS value").Get[item](ctx)
	if err != nil {
		return nil, err
	}
	rows := []map[string]string{}
	for _, i := range items {
		row := map[string]string{"allocation_id": stock.Ref(i.ID), "transfer_id": stock.Ref(i.TransferID), "sku": i.SKU, "source_branch_id": stock.Ref(i.SourceBranchID), "destination_branch_id": stock.Ref(i.DestinationBranchID), "outstanding": i.Quantity.String(), "dispatched_at": i.DispatchedAt.Format(time.RFC3339), "age_days": stock.Ref(int64(date.Now(ctx).Sub(i.DispatchedAt).Hours() / 24))}
		if a.Can("inventory.cost.view", i.SourceBranchID) && a.Can("inventory.cost.view", f.BranchID) {
			row["value"] = i.Value.String()
		}
		rows = append(rows, row)
	}
	return rows, nil
}
