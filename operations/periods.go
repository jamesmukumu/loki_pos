package operations

import (
	"app/access"
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type PeriodInput struct {
	BranchID      int64  `json:"branch_id,string"`
	ClosedThrough string `json:"closed_through"`
	Reason        string `json:"reason"`
}

func ClosePeriod(ctx context.Context, userID, businessID int64, f PeriodInput) (stock.Result, error) {
	if err := credit.Date(f.ClosedThrough); err != nil {
		return stock.Result{}, err
	}
	if len(f.Reason) < 3 || len(f.Reason) > 255 {
		return stock.Result{}, stock.Invalid("Give a period closure reason.")
	}
	var result stock.Result
	err := access.Change(ctx, userID, businessID, "inventory.period.close", f.BranchID, func(ctx context.Context, a models.WorkspaceAccess) error {
		branch, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", f.BranchID).WhereEq("status", "active").First(ctx)
		if err != nil {
			return err
		}
		if f.ClosedThrough > stock.Today(ctx, branch.Timezone) {
			return stock.Invalid("Future periods cannot be closed.")
		}
		p, _, err := model.FirstOrCreate[models.InventoryPeriod](ctx, db.Values{"business_id": businessID, "branch_id": f.BranchID}, db.Values{"id": stock.NewID(ctx)})
		if err != nil {
			return err
		}
		p, err = model.Query[models.InventoryPeriod]().WhereEq("id", p.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if p.ClosedThrough > f.ClosedThrough {
			return stock.Invalid("A closed period cannot be reopened.")
		}
		report, err := Reconcile(ctx, businessID)
		if err != nil {
			return err
		}
		if len(report.Mismatches) > 0 {
			return stock.Conflict("RECONCILIATION_FAILED", "Resolve ledger mismatches before closing the period.")
		}
		p.ClosedThrough = f.ClosedThrough
		p.ClosedBy = a.Membership.ID
		if err := model.Save(ctx, &p); err != nil {
			return err
		}
		result = stock.Result{DocumentID: p.ID, State: "closed"}
		return stock.Audit(ctx, a, f.BranchID, "inventory.period_closed", "inventory_period", p.ID, f.Reason, f)
	})
	return result, err
}
