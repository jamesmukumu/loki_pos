package catalogue

import (
	"app/models"
	"app/stock"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"time"
)

func mediaPermission(ctx context.Context, businessID, documentID int64) (string, int64, error) {
	if documentID == 0 {
		return "catalogue.manage", 0, nil
	}
	doc, err := stock.Document(ctx, businessID, documentID, false)
	if err != nil {
		return "", 0, err
	}
	permission := stock.CreationPermission(doc.Kind)
	if doc.Kind == "count" {
		permission = "counts.review"
	}
	if permission == "" {
		return "", 0, stock.Invalid("Evidence cannot be added to this document type.")
	}
	return permission, stock.ScopeBranch(doc.Kind, doc.BranchID, doc.DestinationBranchID), nil
}
func canManageMedia(ctx context.Context, actor models.WorkspaceAccess, documentID int64) bool {
	if documentID == 0 {
		return actor.Can("catalogue.manage", 0) && actor.Can("catalogue.media.manage", 0)
	}
	permission, branch, err := mediaPermission(ctx, actor.Business.ID, documentID)
	return err == nil && actor.Can(permission, branch)
}
func AttachEvidence(ctx context.Context, userID, businessID, documentID, assetID int64, kind string) (stock.Result, error) {
	permission, branch, err := mediaPermission(ctx, businessID, documentID)
	if err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, permission, branch, "evidence.attach", "", assetID, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if kind != "delivery" && kind != "rejection" && kind != "damage" && kind != "count" {
			return stock.Result{}, stock.Invalid("Choose delivery, rejection, damage or count evidence.")
		}
		if _, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("document_id", documentID).WhereEq("id", assetID).WhereEq("status", "ready").WhereNull("deleted_at").LockForUpdate().First(ctx); err != nil {
			return stock.Result{}, auth.DenyAsNotFound()
		}
		evidence, _, err := model.FirstOrCreate[models.StockEvidence](ctx, db.Values{"business_id": businessID, "document_id": documentID, "asset_id": assetID}, db.Values{"kind": kind, "retain_until": date.Now(ctx).AddDate(7, 0, 0)})
		if err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, branch, "stock.evidence_attached", "stock_evidence", evidence.ID, "Document evidence retained", map[string]string{"document_id": stock.Ref(documentID), "kind": kind})
		return stock.Result{DocumentID: evidence.ID, State: "retained"}, err
	})
}
func RestoreMedia(ctx context.Context, userID, businessID, id int64) (stock.Result, error) {
	return stock.Change(ctx, userID, businessID, "catalogue.manage", 0, "media.restore", "", id, func(ctx context.Context, actor models.WorkspaceAccess) (stock.Result, error) {
		if !actor.Can("catalogue.media.manage", 0) {
			return stock.Result{}, auth.Deny("Media permission required.")
		}
		asset, err := model.Query[models.MediaAsset]().WhereEq("business_id", businessID).WhereEq("document_id", 0).WhereEq("id", id).LockForUpdate().First(ctx)
		if err != nil {
			return stock.Result{}, err
		}
		if asset.DeletedAt == nil || asset.DeletedAt.Add(30*24*time.Hour).Before(date.Now(ctx)) || asset.Status == "purged" {
			return stock.Result{}, stock.Conflict("MEDIA_RECOVERY_EXPIRED", "The recovery period has ended.")
		}
		_, err = model.Query[models.MediaAsset]().WhereEq("id", id).Update(ctx, db.Values{"deleted_at": nil, "status": "ready"})
		if err != nil {
			return stock.Result{}, err
		}
		err = stock.Audit(ctx, actor, 0, "catalogue.media_restored", "media_asset", id, "Image restored within recovery period", nil)
		return stock.Result{DocumentID: id, State: asset.Status}, err
	})
}
