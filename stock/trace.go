package stock

import (
	"app/access"
	"app/models"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
)

func RecallLot(ctx context.Context, userID, businessID, id int64, reason string) (Result, error) {
	var result Result
	err := access.Change(ctx, userID, businessID, "inventory.quarantine.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		if len(reason) < 3 || len(reason) > 1000 {
			return Invalid("Give the recall reason.")
		}
		lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", businessID).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return auth.DenyAsNotFound()
		}
		if lot.Status == "recalled" {
			result = Result{DocumentID: id, State: "recalled"}
			return nil
		}
		lot.Status = "recalled"
		if err := model.Save(ctx, &lot); err != nil {
			return err
		}
		result = Result{DocumentID: id, State: "recalled"}
		return Audit(ctx, actor, 0, "inventory.lot_recalled", "inventory_lot", id, reason, map[string]string{"code": lot.Code, "status": "recalled"})
	})
	return result, err
}
func Trace(ctx context.Context, actor models.WorkspaceAccess, kind string, id int64) (map[string]any, error) {
	branches := VisibleBranches(actor, "inventory.trace.view", false)
	if len(branches) == 0 {
		return nil, auth.Deny("Trace permission is required.")
	}
	column := "lot_id"
	if kind == "serials" {
		column = "serial_id"
	} else if kind != "lots" {
		return nil, Invalid("Unknown tracking resource.")
	}
	entries, err := model.Query[models.StockEntry]().WhereEq("business_id", actor.Business.ID).WhereIn("branch_id", branches).WhereEq(column, id).OrderByDesc("id").Limit(500).Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, auth.DenyAsNotFound()
	}
	result := []map[string]any{}
	for _, entry := range entries {
		row := Public(entry)
		if actor.Can("inventory.cost.view", entry.BranchID) {
			row["value"] = entry.Value.String()
		}
		journal, err := model.Query[models.StockJournal]().WhereEq("business_id", actor.Business.ID).WhereEq("id", entry.JournalID).First(ctx)
		if err != nil {
			return nil, err
		}
		row["document_id"] = Ref(journal.DocumentID)
		row["reason"] = journal.Reason
		row["business_date"] = journal.BusinessDate
		result = append(result, row)
	}
	return map[string]any{"entries": result, "limit": 500}, nil
}
