package operations

import (
	"app/models"
	"app/reports"
	"app/sales"
	"app/stock"
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"log/slog"
	"time"
)

type Maintenance struct{}

func (Maintenance) Handle(ctx context.Context) error {
	if err := sales.ExpireReservations(ctx); err != nil {
		return err
	}
	expired, err := model.Query[models.ReportJob]().Where("expires_at", "<=", date.Now(ctx)).Where("status", "!=", "expired").OrderBy("id").Limit(100).Get(ctx)
	if err != nil {
		return err
	}
	for _, job := range expired {
		if job.Path != "" {
			if err := storage.From(ctx).Disk("local").Delete(ctx, job.Path); err != nil {
				return err
			}
		}
		job.Status = "expired"
		job.Path = ""
		if err := model.Save(ctx, &job); err != nil {
			return err
		}
	}
	waiting, err := model.Query[models.InventoryOutbox]().WhereIn("status", []string{"pending", "processing", "failed"}).Where("created_at", "<", date.Now(ctx).Add(-60*time.Second)).OrderBy("id").Limit(1).Get(ctx)
	if err != nil {
		return err
	}
	if len(waiting) > 0 {
		slog.WarnContext(ctx, "Inventory outbox delayed", "event_id", waiting[0].ID, "status", waiting[0].Status)
	}
	frozen, err := model.Query[models.StockDocument]().WhereEq("kind", "count").WhereIn("status", []string{"frozen", "counting", "submitted", "recount_required", "pending_approval"}).Where("frozen_at", "<", date.Now(ctx).Add(-4*time.Hour)).Count(ctx)
	if err != nil {
		return err
	}
	if frozen > 0 {
		slog.WarnContext(ctx, "Stocktakes require supervisor attention", "stale_counts", frozen)
	}
	return nil
}

type Nightly struct{}

func (Nightly) Handle(ctx context.Context) error {
	for businesses, err := range model.Query[models.Business]().WhereEq("status", "active").OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, business := range businesses {
			result, err := Reconcile(ctx, business.ID)
			if err != nil {
				return err
			}
			if len(result.Mismatches) > 0 {
				if err := Block(ctx, business.ID, "Nightly ledger reconciliation mismatch"); err != nil {
					return err
				}
				slog.ErrorContext(ctx, "Ledger reconciliation mismatch; posting blocked", "business_id", business.ID, "mismatches", result.Mismatches)
			}
			type owner struct{ UserID int64 }
			person, err := db.Table("role_assignments as a").Join("roles as r", "r.id", "=", "a.role_id").Join("memberships as m", "m.id", "=", "a.membership_id").WhereEq("a.business_id", business.ID).WhereEq("r.business_id", business.ID).WhereEq("m.business_id", business.ID).WhereEq("r.is_owner", true).WhereEq("m.status", "active").OrderBy("m.id").Select("m.user_id").First[owner](ctx)
			if db.IsNotFound(err) {
				continue
			}
			if err != nil {
				return err
			}
			actor, err := models.LoadWorkspaceAccess(ctx, person.UserID, business.ID)
			if err != nil {
				return err
			}
			for _, branch := range actor.Branches {
				suggestions, err := reports.Replenishment(ctx, actor, branch.ID)
				if err != nil {
					return err
				}
				if _, err := model.Query[models.ReplenishmentAlert]().WhereEq("business_id", business.ID).WhereEq("branch_id", branch.ID).Update(ctx, db.Values{"status": "resolved"}); err != nil {
					return err
				}
				for _, s := range suggestions {
					alert, _, err := model.FirstOrCreate[models.ReplenishmentAlert](ctx, db.Values{"business_id": business.ID, "branch_id": branch.ID, "variant_id": s.VariantID, "condition": "minimum"}, db.Values{"id": stock.NewID(ctx)})
					if err != nil {
						return err
					}
					alert.Status = "active"
					alert.Quantity = s.Suggested
					if err := model.Save(ctx, &alert); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}
