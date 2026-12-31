package stock

import (
	"app/models"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
)

func ResolveTransferLoss(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "transfers.resolve_loss", initial.BranchID, "transfer.loss:"+Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "transfer_loss" || doc.Status != "pending_approval" {
			return Result{}, Conflict("INVALID_STATE", "Submit and independently approve the transit loss first.")
		}
		if err := Approved(ctx, doc, "transfers.resolve_loss"); err != nil {
			return Result{}, err
		}
		parent, err := Document(ctx, businessID, doc.ParentID, true)
		if err != nil {
			return Result{}, err
		}
		if parent.Kind != "transfer" {
			return Result{}, Invalid("Loss source is not a transfer.")
		}
		lines, err := Lines(ctx, businessID, id)
		if err != nil {
			return Result{}, err
		}
		keys := []ValuationKey{}
		for _, line := range lines {
			keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
		}
		ledger, err := Prepare(ctx, actor, doc, nil, keys)
		if err != nil {
			return Result{}, err
		}
		if _, err := ledger.Start(ctx, "loss"); err != nil {
			return Result{}, err
		}
		for _, line := range lines {
			allocation, err := model.Query[models.StockAllocation]().WhereEq("business_id", businessID).WhereEq("id", line.SourceLineID).LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
			source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", parent.ID).WhereEq("id", allocation.SourceLineID).WhereEq("variant_id", line.VariantID).LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
			remaining := allocation.Quantity.Sub(allocation.Received).Sub(allocation.Lost)
			if line.Quantity.Sign() <= 0 || line.Quantity.Cmp(remaining) > 0 {
				return Result{}, Conflict("LOSS_EXCEEDED", "Loss exceeds the transfer's outstanding transit quantity.")
			}
			value := line.Quantity.Mul(allocation.Value.Sub(allocation.ReceivedValue).Sub(allocation.LostValue)).Div(remaining, 8)
			if line.Quantity.Equal(remaining) {
				value = allocation.Value.Sub(allocation.ReceivedValue).Sub(allocation.LostValue)
			}
			balance, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("id", allocation.BalanceID).WhereEq("transit_id", parent.ID).LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, err
			}
			if err := ledger.Move(ctx, &balance, line.Quantity.Neg(), value.Neg(), 0); err != nil {
				return Result{}, err
			}
			allocation.Lost = allocation.Lost.Add(line.Quantity)
			allocation.LostValue = allocation.LostValue.Add(value)
			if err := model.Save(ctx, &allocation); err != nil {
				return Result{}, err
			}
			source.Cancelled = source.Cancelled.Add(line.Quantity)
			if err := model.Save(ctx, &source); err != nil {
				return Result{}, err
			}
			if err := SetCustody(ctx, businessID, allocation.SerialID, 0, 0, "lost", "lost"); err != nil {
				return Result{}, err
			}
		}
		if err := refreshTransferState(ctx, &parent); err != nil {
			return Result{}, err
		}
		return ledger.Finish(ctx, "transfer.loss_resolved")
	})
}
