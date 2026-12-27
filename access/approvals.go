package access

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/models"
)

var approvalRequestPermissions = map[string]string{"purchasing.approve": "purchasing.create", "adjustments.approve": "adjustments.create", "counts.reconcile": "counts.enter", "transfers.resolve_loss": "transfers.dispatch", "credit.exceptions.approve": "credit.issue", "credit.writeoff.approve": "credit.view", "transfers.approve": "transfers.request", "supplier_returns.approve": "supplier_returns.create", "inventory.opening.approve": "inventory.opening.create"}

type PolicyInput struct {
	ThresholdMinor int64 `json:"threshold_minor,string"`
	Revision       int64 `json:"revision"`
}

func (f *PolicyInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.ThresholdMinor, rule.Min(0)), rule.Field(&f.Revision, rule.Min(1)))
}
func SaveApprovalPolicy(ctx context.Context, userID, businessID, id int64, form PolicyInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	return Change(ctx, userID, businessID, "approvals.manage", 0, func(ctx context.Context, actor models.WorkspaceAccess) error {
		policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
		if db.IsNotFound(err) {
			return auth.DenyAsNotFound()
		}
		if err != nil {
			return err
		}
		if policy.Revision != form.Revision {
			return Invalid("revision", "This policy changed. Reload before editing.")
		}
		if policy.Operation != "purchasing.approve" && policy.Operation != "adjustments.approve" && form.ThresholdMinor != 0 {
			return Invalid("threshold_minor", "This operation always requires independent approval.")
		}
		before := policy
		policy.ThresholdMinor = form.ThresholdMinor
		policy.Independent = true
		policy.Revision++
		if err := model.Save(ctx, &policy); err != nil {
			return err
		}
		return audit(ctx, actor, 0, "approval_policy.updated", "approval_policy", id, "Approval threshold updated", map[string]any{"before": before, "after": policy})
	})
}

type ApprovalInput struct {
	Operation        string `json:"operation"`
	BranchID         int64  `json:"branch_id,string"`
	DocumentRef      string `json:"document_ref"`
	DocumentRevision int64  `json:"document_revision"`
	AmountMinor      int64  `json:"amount_minor,string"`
	Reason           string `json:"reason"`
}

func (f *ApprovalInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Operation, rule.Required, rule.Max(80)), rule.Field(&f.DocumentRef, rule.Required, rule.Max(100)), rule.Field(&f.DocumentRevision, rule.Min(1)), rule.Field(&f.AmountMinor, rule.Min(0)), rule.Field(&f.Reason, rule.Required, rule.Max(1000)))
}
func RequestApproval(ctx context.Context, userID, businessID int64, form ApprovalInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	permission, ok := approvalRequestPermissions[form.Operation]
	if !ok {
		return Invalid("operation", "Unknown approval operation.")
	}
	return Change(ctx, userID, businessID, permission, form.BranchID, func(ctx context.Context, actor models.WorkspaceAccess) error {
		count, err := model.Query[models.StockDocument]().WhereEq("business_id", businessID).WhereEq("reference", form.DocumentRef).Count(ctx)
		if err != nil {
			return err
		}
		if count > 0 {
			return Invalid("document_ref", "Submit inventory approvals from the source document screen.")
		}
		policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", businessID).WhereEq("operation", form.Operation).First(ctx)
		if err != nil {
			return err
		}
		existing, err := model.Query[models.Approval]().WhereEq("business_id", businessID).WhereEq("operation", form.Operation).WhereEq("document_ref", form.DocumentRef).WhereEq("document_revision", form.DocumentRevision).Count(ctx)
		if err != nil {
			return err
		}
		if existing > 0 {
			return Invalid("document_ref", "This document revision already has an approval request.")
		}
		approval := models.Approval{ID: newID(ctx), BusinessID: businessID, BranchID: form.BranchID, Operation: form.Operation, DocumentRef: form.DocumentRef, DocumentRevision: form.DocumentRevision, AmountMinor: form.AmountMinor, PolicyRevision: policy.Revision, RequestedBy: actor.Membership.ID, Status: "pending", Reason: form.Reason}
		if err := model.Create(ctx, &approval); err != nil {
			return err
		}
		return audit(ctx, actor, form.BranchID, "approval.requested", "approval", approval.ID, form.Reason, form)
	})
}

type DecisionInput struct {
	Status string `json:"status"`
	Reason string `json:"reason"`
}

func (f *DecisionInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Status, rule.Required, rule.In("approved", "rejected")), rule.Field(&f.Reason, rule.Required, rule.Max(1000)))
}
func DecideApproval(ctx context.Context, userID, businessID, id int64, form DecisionInput) error {
	if err := Validate(ctx, &form); err != nil {
		return err
	}
	item, err := model.Query[models.Approval]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if db.IsNotFound(err) {
		return auth.DenyAsNotFound()
	}
	if err != nil {
		return err
	}
	return Change(ctx, userID, businessID, item.Operation, item.BranchID, func(ctx context.Context, actor models.WorkspaceAccess) error {
		item, err := model.Query[models.Approval]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
		if err != nil {
			return err
		}
		if item.Status != "pending" {
			return Invalid("approval", "This request has already been decided.")
		}
		if item.RequestedBy == actor.Membership.ID {
			return auth.Deny("You cannot approve or reject your own request.")
		}
		if item.SourceDocumentID != 0 {
			doc, err := model.Query[models.StockDocument]().WhereEq("business_id", businessID).WhereEq("id", item.SourceDocumentID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			if doc.CreatedBy == actor.Membership.ID || doc.UpdatedBy == actor.Membership.ID {
				return auth.Deny("Another authorized member must independently review this document.")
			}
			if doc.Kind == "count" {
				counted, err := models.HasCounted(ctx, businessID, doc.ID, actor.Membership.ID)
				if err != nil {
					return err
				}
				if counted {
					return auth.Deny("A counter cannot approve their own stocktake.")
				}
			}
			hash, err := models.StockApprovalHash(ctx, doc)
			if err != nil {
				return err
			}
			if doc.ApprovalID != item.ID || doc.Status != "pending_approval" || doc.CommercialRevision != item.DocumentRevision || item.SourceHash != hash {
				return Invalid("approval", "The source document changed. Request approval for its current commercial revision.")
			}
		}
		policy, err := model.Query[models.ApprovalPolicy]().WhereEq("business_id", businessID).WhereEq("operation", item.Operation).First(ctx)
		if err != nil {
			return err
		}
		if policy.Revision != item.PolicyRevision {
			return Invalid("approval", "The approval policy changed. A new document revision must be submitted.")
		}
		now := date.Now(ctx)
		item.Status = form.Status
		item.DecidedBy = &actor.Membership.ID
		item.DecidedAt = &now
		if err := model.Save(ctx, &item); err != nil {
			return err
		}
		return audit(ctx, actor, item.BranchID, "approval.decided", "approval", id, form.Reason, map[string]string{"status": form.Status})
	})
}
