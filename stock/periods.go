package stock

import (
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func CheckPeriod(ctx context.Context, businessID, branchID int64, day string) error {
	period, _, err := model.FirstOrCreate[models.InventoryPeriod](ctx, db.Values{"business_id": businessID, "branch_id": branchID}, db.Values{"id": NewID(ctx), "closed_through": "", "closed_by": 0})
	if err != nil {
		return err
	}
	period, err = model.Query[models.InventoryPeriod]().WhereEq("id", period.ID).SharedLock().First(ctx)
	if err != nil {
		return err
	}
	if period.ClosedThrough != "" && day <= period.ClosedThrough {
		return Conflict("PERIOD_CLOSED", "This posting date is in a closed period.")
	}
	blocked, err := model.Query[models.PostingBlock]().WhereEq("business_id", businessID).WhereEq("branch_id", branchID).WhereEq("active", true).Count(ctx)
	if err != nil {
		return err
	}
	if blocked > 0 {
		return Conflict("POSTING_BLOCKED", "Posting is blocked pending reconciliation.")
	}
	return nil
}
