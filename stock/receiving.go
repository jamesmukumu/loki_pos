package stock

import (
	"app/models"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

func PostDocument(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	permission := map[string]string{"opening": "inventory.opening.post", "goods_receipt": "receiving.post", "adjustment": "adjustments.post", "reclassification": "inventory.quarantine.manage", "supplier_return": "supplier_returns.dispatch"}[initial.Kind]
	if permission == "" {
		return Result{}, Invalid("Use the dedicated workflow action for this document.")
	}
	return Change(ctx, userID, businessID, permission, initial.BranchID, "document.post:"+Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Kind == "goods_receipt" {
			if doc.Status != "draft" {
				return Result{}, Conflict("INVALID_STATE", "Only a draft receipt can be posted.")
			}
		} else {
			if doc.Status != "pending_approval" {
				return Result{}, Conflict("INVALID_STATE", "Submit this document for approval before posting.")
			}
			if err := Approved(ctx, doc, approvalOperations[doc.Kind]); err != nil {
				return Result{}, err
			}
		}
		lines, err := Lines(ctx, businessID, doc.ID)
		if err != nil {
			return Result{}, err
		}
		if len(lines) == 0 {
			return Result{}, Invalid("There are no lines to post.")
		}
		var parent models.StockDocument
		if doc.ParentID != 0 {
			parent, err = Document(ctx, businessID, doc.ParentID, true)
			if err != nil {
				return Result{}, err
			}
		}
		if doc.Kind == "goods_receipt" {
			if parent.Kind != "purchase_order" || (parent.Status != "issued" && parent.Status != "partially_received") {
				return Result{}, Conflict("INVALID_STATE", "Receipt requires an issued purchase order with outstanding quantities.")
			}
			if err := Approved(ctx, parent, "purchasing.approve"); err != nil {
				return Result{}, err
			}
		}
		if doc.Kind == "supplier_return" && (parent.Kind != "goods_receipt" || parent.Status != "posted") {
			return Result{}, Conflict("INVALID_STATE", "Supplier return requires a posted original receipt.")
		}
		locations := []int64{}
		keys := []ValuationKey{}
		for _, line := range lines {
			locations = append(locations, line.LocationID)
			keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
		}
		ledger, err := Prepare(ctx, actor, doc, locations, keys)
		if err != nil {
			return Result{}, err
		}
		if doc.Kind == "opening" {
			count, err := model.Query[models.StockEntry]().WhereEq("business_id", businessID).WhereIn("location_id", locations).Count(ctx)
			if err != nil {
				return Result{}, err
			}
			if count > 0 {
				return Result{}, Conflict("OPENING_CLOSED", "This location already has stock history. Use an approved adjustment or receipt.")
			}
		}
		if _, err := ledger.Start(ctx, "post"); err != nil {
			return Result{}, err
		}
		for i := range lines {
			line := &lines[i]
			variant, err := model.Query[models.Variant]().WhereEq("business_id", businessID).WhereEq("id", line.VariantID).First(ctx)
			if err != nil {
				return Result{}, err
			}
			incoming := doc.Kind == "opening" || doc.Kind == "goods_receipt" || (doc.Kind == "adjustment" && line.Quantity.Sign() > 0)
			lotID, serialID := int64(0), int64(0)
			if doc.Kind != "goods_receipt" || line.Accepted.Add(line.Quarantined).Sign() > 0 {
				lotID, serialID, err = ledger.Tracking(ctx, variant, *line, incoming)
			}
			if err != nil {
				return Result{}, err
			}
			line.LotID = lotID
			line.SerialID = serialID
			if lotID != 0 {
				lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", businessID).WhereEq("id", lotID).First(ctx)
				if err != nil {
					return Result{}, err
				}
				line.ExpiresOn = lot.ExpiresOn
				if lot.Status != "active" && incoming && line.Accepted.Sign() > 0 {
					return Result{}, Conflict("LOT_UNAVAILABLE", "Recalled goods must be quarantined.")
				}
			}
			if doc.Kind == "goods_receipt" {
				source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", parent.ID).WhereEq("id", line.SourceLineID).LockForUpdate().First(ctx)
				if err != nil {
					return Result{}, auth.DenyAsNotFound()
				}
				owned := line.Accepted.Add(line.Quarantined)
				if source.Completed.Add(source.Cancelled).Add(owned).Cmp(source.Quantity) > 0 {
					return Result{}, Conflict("OVER_RECEIPT", "Accepted and quarantined quantities exceed the purchase order's outstanding quantity.")
				}
				if !line.UnitCost.Equal(source.UnitCost) || !line.TaxRate.Equal(source.TaxRate) || line.ConversionID != source.ConversionID {
					return Result{}, Conflict("REVISION_CONFLICT", "The purchase order's commercial snapshot changed. Recreate this receipt.")
				}
				if variant.Tracking == "serial" && owned.Sign() > 0 && !owned.Equal(numeric.FromInt(1)) {
					return Result{}, Invalid("Receive each serialized unit on its own line.")
				}
				value := owned.Mul(source.UnitCost).Add(line.LandedCost).Mul(numeric.FromInt(1).Add(source.TaxRate.Div(numeric.FromInt(100), 8))).Round(8)
				acceptedValue := numeric.Decimal{}
				if owned.Sign() > 0 {
					acceptedValue = value.Mul(line.Accepted).Div(owned, 8)
				}
				acceptedBucket := "sellable"
				if line.ExpiresOn != "" && line.ExpiresOn <= ledger.Journal.BusinessDate {
					acceptedBucket = "expired"
				}
				if line.Accepted.Sign() > 0 {
					balance, err := ledger.Balance(ctx, variant.ID, doc.BranchID, line.LocationID, 0, lotID, serialID, acceptedBucket)
					if err != nil {
						return Result{}, err
					}
					if err := ledger.Move(ctx, &balance, line.Accepted, acceptedValue, line.ID); err != nil {
						return Result{}, err
					}
				}
				if line.Quarantined.Sign() > 0 {
					balance, err := ledger.Balance(ctx, variant.ID, doc.BranchID, line.LocationID, 0, lotID, serialID, "quarantine")
					if err != nil {
						return Result{}, err
					}
					if err := ledger.Move(ctx, &balance, line.Quarantined, value.Sub(acceptedValue), line.ID); err != nil {
						return Result{}, err
					}
				}
				if serialID != 0 {
					bucket := acceptedBucket
					if line.Quarantined.Sign() > 0 {
						bucket = "quarantine"
					}
					if err := SetCustody(ctx, businessID, serialID, line.LocationID, 0, bucket, "on_hand"); err != nil {
						return Result{}, err
					}
				}
				source.Completed = source.Completed.Add(owned)
				source.Rejected = source.Rejected.Add(line.Rejected)
				if err := model.Save(ctx, &source); err != nil {
					return Result{}, err
				}
			} else {
				quantity := line.Quantity
				if doc.Kind == "supplier_return" {
					quantity = quantity.Neg()
					source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", parent.ID).WhereEq("id", line.SourceLineID).LockForUpdate().First(ctx)
					if err != nil {
						return Result{}, auth.DenyAsNotFound()
					}
					if source.LotID != lotID || source.SerialID != serialID {
						return Result{}, Invalid("Return tracking must match the original receipt.")
					}
					if source.Cancelled.Add(line.Quantity).Cmp(source.Accepted.Add(source.Quarantined)) > 0 {
						return Result{}, Conflict("RETURN_EXCEEDED", "Return exceeds the original receipt's remaining eligible quantity.")
					}
					source.Cancelled = source.Cancelled.Add(line.Quantity)
					if err := model.Save(ctx, &source); err != nil {
						return Result{}, err
					}
				}
				balance, err := ledger.Balance(ctx, variant.ID, doc.BranchID, line.LocationID, 0, lotID, serialID, line.Bucket)
				if err != nil {
					return Result{}, err
				}
				if doc.Kind == "reclassification" {
					if quantity.Sign() <= 0 || line.TargetBucket == "" || line.TargetBucket == line.Bucket {
						return Result{}, Invalid("Choose different buckets and a positive reclassification quantity.")
					}
					if line.TargetBucket == "transit" {
						return Result{}, Invalid("Use a transfer to move goods into transit.")
					}
					value := ledger.IssueValue(doc.BranchID, variant.ID, quantity)
					if err := ledger.Move(ctx, &balance, quantity.Neg(), value.Neg(), 0); err != nil {
						return Result{}, err
					}
					target, err := ledger.Balance(ctx, variant.ID, doc.BranchID, line.LocationID, 0, lotID, serialID, line.TargetBucket)
					if err != nil {
						return Result{}, err
					}
					if line.TargetBucket == "sellable" && lotID != 0 {
						lot, err := model.Find[models.InventoryLot](ctx, lotID)
						if err != nil {
							return Result{}, err
						}
						if lot.Status != "active" || lot.ExpiresOn != "" && lot.ExpiresOn <= ledger.Journal.BusinessDate {
							return Result{}, Conflict("LOT_UNAVAILABLE", "Expired or recalled goods cannot be released as sellable.")
						}
					}
					if err := ledger.Move(ctx, &target, quantity, value, 0); err != nil {
						return Result{}, err
					}
					if err := SetCustody(ctx, businessID, serialID, line.LocationID, 0, line.TargetBucket, "on_hand"); err != nil {
						return Result{}, err
					}
				} else {
					unitCost := line.UnitCost
					if quantity.Sign() < 0 {
						unitCost = ledger.Average(doc.BranchID, variant.ID)
					}
					if quantity.Sign() > 0 && line.ExpiresOn != "" && line.ExpiresOn <= ledger.Journal.BusinessDate && line.Bucket == "sellable" {
						return Result{}, Invalid("Expired opening or found goods must enter an unavailable bucket.")
					}
					value := quantity.Mul(unitCost).Round(8)
					if quantity.Sign() < 0 {
						value = ledger.IssueValue(doc.BranchID, variant.ID, quantity.Abs()).Neg()
					}
					if err := ledger.Move(ctx, &balance, quantity, value, line.ID); err != nil {
						return Result{}, err
					}
					status := "on_hand"
					if balance.Quantity.IsZero() {
						status = "issued"
					}
					if err := SetCustody(ctx, businessID, serialID, line.LocationID, 0, line.Bucket, status); err != nil {
						return Result{}, err
					}
				}
			}
			if err := model.Save(ctx, line); err != nil {
				return Result{}, err
			}
		}
		if doc.Kind == "goods_receipt" {
			remaining, err := Lines(ctx, businessID, parent.ID)
			if err != nil {
				return Result{}, err
			}
			complete := true
			for _, line := range remaining {
				if line.Completed.Add(line.Cancelled).Cmp(line.Quantity) < 0 {
					complete = false
				}
			}
			parent.Status = "partially_received"
			if complete {
				parent.Status = "received"
			}
			parent.Revision++
			if err := model.Save(ctx, &parent); err != nil {
				return Result{}, err
			}
		}
		return ledger.Finish(ctx, "inventory."+doc.Kind+"_posted")
	})
}

func CloseOrder(ctx context.Context, userID, businessID, id, revision int64, key, reason string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "purchasing.issue", initial.BranchID, "purchase_order.close:"+Ref(id), key, struct {
		Revision int64
		Reason   string
	}{revision, reason}, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if doc.Kind != "purchase_order" || (doc.Status != "issued" && doc.Status != "partially_received" && doc.Status != "received") {
			return Result{}, Conflict("INVALID_STATE", "This purchase order cannot be closed.")
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if len(reason) < 3 || len(reason) > 1000 {
			return Result{}, Invalid("Give a close-out reason.")
		}
		lines, err := Lines(ctx, businessID, id)
		if err != nil {
			return Result{}, err
		}
		for _, line := range lines {
			line.Cancelled = line.Quantity.Sub(line.Completed)
			if err := model.Save(ctx, &line); err != nil {
				return Result{}, err
			}
		}
		doc.Reason = reason
		return UpdateState(ctx, actor, &doc, "closed", "purchasing.closed")
	})
}
