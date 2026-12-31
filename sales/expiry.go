package sales

import (
	"app/access"
	"app/credit"
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

func ExpireReservations(ctx context.Context) error {
	candidates, err := model.Query[models.StockReservation]().WhereEq("purpose", "sale").WhereEq("status", "active").Where("expires_at", "<=", date.Now(ctx)).OrderBy("expires_at").OrderBy("id").Limit(100).Get(ctx)
	if err != nil {
		return err
	}
	for _, candidate := range candidates {
		if err := db.TransactionWithAttempts(ctx, 3, func(ctx context.Context) error {
			sale, err := Find(ctx, candidate.BusinessID, candidate.DocumentID, true)
			if err != nil {
				return err
			}
			if sale.Status == "fulfilled" || sale.Status == "cancelled" {
				candidate.Status = "consumed"
				return model.Save(ctx, &candidate)
			}
			reservation, err := model.Query[models.StockReservation]().WhereEq("business_id", sale.BusinessID).WhereEq("id", candidate.ID).First(ctx)
			if err != nil {
				return err
			}
			if reservation.Status != "active" || reservation.ExpiresAt.After(date.Now(ctx)) {
				return nil
			}
			if sale.CustomerID != 0 {
				account, err := credit.Account(ctx, sale.BusinessID, sale.CustomerID)
				if err != nil {
					return err
				}
				hold, err := remainingHold(ctx, sale.BusinessID, sale.ID)
				if err != nil {
					return err
				}
				if err := clearHold(ctx, &account, &hold); err != nil {
					return err
				}
			}
			if err := stock.ReleaseSale(ctx, sale.BusinessID, sale.ID); err != nil {
				return err
			}
			sale.Status = "draft"
			if sale.FulfilledMinor > 0 {
				sale.Status = "partially_fulfilled"
			}
			sale.Revision++
			if err := model.Save(ctx, &sale); err != nil {
				return err
			}
			business, err := model.Query[models.Business]().WhereEq("id", sale.BusinessID).First(ctx)
			if err != nil {
				return err
			}
			member, err := model.Query[models.Membership]().WhereEq("business_id", sale.BusinessID).WhereEq("id", sale.CreatedBy).First(ctx)
			if err != nil {
				return err
			}
			return access.RecordAudit(ctx, models.WorkspaceAccess{Business: business, Membership: member}, sale.BranchID, "sale.reservation_expired", "sale", sale.ID, "Scheduled expiry of the originating reservation", map[string]bool{"scheduled": true})
		}); err != nil {
			return err
		}
	}
	return nil
}
