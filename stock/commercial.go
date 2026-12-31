package stock

import (
	"app/models"
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

// Commercial callers own the transaction, including all financial writes.
func ReserveSale(ctx context.Context, actor models.WorkspaceAccess, doc models.StockDocument, lines []models.StockDocumentLine) error {
	keys := []ValuationKey{}
	for _, line := range lines {
		keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
	}
	if _, err := Prepare(ctx, actor, doc, []int64{doc.LocationID}, keys); err != nil {
		return err
	}
	reservation := models.StockReservation{BusinessID: doc.BusinessID, DocumentID: doc.ID, Purpose: "sale", Status: "active", Revision: 1, ExpiresAt: date.Now(ctx).Add(15 * time.Minute)}
	existing, _, err := model.FirstOrCreate[models.StockReservation](ctx, db.Values{"business_id": doc.BusinessID, "document_id": doc.ID, "purpose": "sale"}, db.Values{"id": reservation.ID, "status": "released", "revision": 0, "expires_at": reservation.ExpiresAt})
	if err != nil {
		return err
	}
	reservation = existing
	reservation.Status = "active"
	reservation.Revision++
	reservation.ExpiresAt = date.Now(ctx).Add(15 * time.Minute)
	if err := model.Save(ctx, &reservation); err != nil {
		return err
	}
	for _, line := range lines {
		remaining := line.Quantity.Sub(line.Completed)
		balances, err := eligibleBalances(ctx, doc, line)
		if err != nil {
			return err
		}
		for _, balance := range balances {
			balance, err = model.Query[models.StockBalance]().WhereEq("business_id", doc.BusinessID).WhereEq("id", balance.ID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			take := balance.Quantity.Sub(balance.Reserved)
			if take.Cmp(remaining) > 0 {
				take = remaining
			}
			if take.Sign() <= 0 {
				continue
			}
			balance.Reserved = balance.Reserved.Add(take)
			balance.Revision++
			if err := model.Save(ctx, &balance); err != nil {
				return err
			}
			old, created, err := model.FirstOrCreate[models.StockReservationLine](ctx, db.Values{"business_id": doc.BusinessID, "reservation_id": reservation.ID, "document_line_id": line.ID, "balance_id": balance.ID}, db.Values{"id": NewID(ctx), "quantity": take, "remaining": take})
			if err != nil {
				return err
			}
			if !created {
				old.Quantity = old.Quantity.Add(take)
				old.Remaining = old.Remaining.Add(take)
				if err := model.Save(ctx, &old); err != nil {
					return err
				}
			}
			remaining = remaining.Sub(take)
		}
		if remaining.Sign() > 0 {
			return Conflict("INSUFFICIENT_STOCK", "There is not enough eligible stock to reserve this sale.")
		}
	}
	return nil
}

func ReleaseSale(ctx context.Context, businessID, saleID int64) error {
	reservation, err := model.Query[models.StockReservation]().WhereEq("business_id", businessID).WhereEq("document_id", saleID).WhereEq("purpose", "sale").LockForUpdate().First(ctx)
	if db.IsNotFound(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if reservation.Status != "active" {
		return nil
	}
	lines, err := model.Query[models.StockReservationLine]().WhereEq("business_id", businessID).WhereEq("reservation_id", reservation.ID).OrderBy("balance_id").LockForUpdate().Get(ctx)
	if err != nil {
		return err
	}
	for _, line := range lines {
		b, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("id", line.BalanceID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		b.Reserved = b.Reserved.Sub(line.Remaining)
		if b.Reserved.Sign() < 0 {
			return Conflict("RESERVATION_CONFLICT", "Reservation totals do not reconcile.")
		}
		b.Revision++
		if err := model.Save(ctx, &b); err != nil {
			return err
		}
		line.Remaining = numeric.Decimal{}
		if err := model.Save(ctx, &line); err != nil {
			return err
		}
	}
	reservation.Status = "released"
	reservation.Revision++
	return model.Save(ctx, &reservation)
}

type SaleIssue struct {
	LineID   int64
	Quantity numeric.Decimal
}

func IssueSale(ctx context.Context, actor models.WorkspaceAccess, order, doc models.StockDocument, issues []SaleIssue) ([]models.StockDocumentLine, Result, error) {
	lines, err := Lines(ctx, actor.Business.ID, order.ID)
	if err != nil {
		return nil, Result{}, err
	}
	keys := []ValuationKey{}
	byID := map[int64]models.StockDocumentLine{}
	for _, line := range lines {
		keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
		byID[line.ID] = line
	}
	ledger, err := Prepare(ctx, actor, doc, []int64{doc.LocationID}, keys)
	if err != nil {
		return nil, Result{}, err
	}
	reservation, err := model.Query[models.StockReservation]().WhereEq("business_id", doc.BusinessID).WhereEq("document_id", order.ID).WhereEq("purpose", "sale").LockForUpdate().First(ctx)
	if err != nil {
		return nil, Result{}, err
	}
	if reservation.Status != "active" || !reservation.ExpiresAt.After(date.Now(ctx)) {
		return nil, Result{}, Conflict("RESERVATION_EXPIRED", "Reserve the remaining order again before fulfilling it.")
	}
	if _, err := ledger.Start(ctx, "fulfill"); err != nil {
		return nil, Result{}, err
	}
	posted := []models.StockDocumentLine{}
	for _, issue := range issues {
		source, ok := byID[issue.LineID]
		if !ok || issue.Quantity.Sign() <= 0 || issue.Quantity.Cmp(source.Quantity.Sub(source.Completed)) > 0 {
			return nil, Result{}, Invalid("Select an outstanding sale line and quantity.")
		}
		allocations, err := model.Query[models.StockReservationLine]().WhereEq("business_id", doc.BusinessID).WhereEq("reservation_id", reservation.ID).WhereEq("document_line_id", source.ID).OrderBy("balance_id").LockForUpdate().Get(ctx)
		if err != nil {
			return nil, Result{}, err
		}
		remaining := issue.Quantity
		for _, allocation := range allocations {
			take := allocation.Remaining
			if take.Cmp(remaining) > 0 {
				take = remaining
			}
			if take.Sign() <= 0 {
				continue
			}
			b, err := model.Query[models.StockBalance]().WhereEq("business_id", doc.BusinessID).WhereEq("id", allocation.BalanceID).LockForUpdate().First(ctx)
			if err != nil {
				return nil, Result{}, err
			}
			if b.LotID != 0 {
				lot, err := model.Query[models.InventoryLot]().WhereEq("business_id", doc.BusinessID).WhereEq("id", b.LotID).First(ctx)
				if err != nil {
					return nil, Result{}, err
				}
				if lot.Status != "active" || lot.ExpiresOn != "" && lot.ExpiresOn <= ledger.Journal.BusinessDate {
					return nil, Result{}, Conflict("LOT_UNAVAILABLE", "Reserved goods are expired or recalled.")
				}
			}
			value := ledger.IssueValue(doc.BranchID, b.VariantID, take)
			line := models.StockDocumentLine{BusinessID: doc.BusinessID, DocumentID: doc.ID, SourceLineID: source.ID, VariantID: source.VariantID, ConversionID: source.ConversionID, Factor: source.Factor, LocationID: b.LocationID, LotID: b.LotID, SerialID: b.SerialID, Bucket: b.Bucket, Quantity: take, UnitCost: value.Div(take, 8), LandedCost: value, SKU: source.SKU, Name: source.Name}
			if err := model.Create(ctx, &line); err != nil {
				return nil, Result{}, err
			}
			b.Reserved = b.Reserved.Sub(take)
			if err := ledger.Move(ctx, &b, take.Neg(), value.Neg(), line.ID); err != nil {
				return nil, Result{}, err
			}
			if err := SetCustody(ctx, doc.BusinessID, b.SerialID, 0, 0, "", "sold"); err != nil {
				return nil, Result{}, err
			}
			allocation.Remaining = allocation.Remaining.Sub(take)
			if err := model.Save(ctx, &allocation); err != nil {
				return nil, Result{}, err
			}
			remaining = remaining.Sub(take)
			posted = append(posted, line)
		}
		if remaining.Sign() > 0 {
			return nil, Result{}, Conflict("INSUFFICIENT_STOCK", "The reservation does not cover this fulfillment.")
		}
		source.Completed = source.Completed.Add(issue.Quantity)
		if err := model.Save(ctx, &source); err != nil {
			return nil, Result{}, err
		}
	}
	remaining, err := model.Query[models.StockReservationLine]().WhereEq("business_id", doc.BusinessID).WhereEq("reservation_id", reservation.ID).Where("remaining", ">", 0).Count(ctx)
	if err != nil {
		return nil, Result{}, err
	}
	if remaining == 0 {
		reservation.Status = "consumed"
		reservation.Revision++
		if err := model.Save(ctx, &reservation); err != nil {
			return nil, Result{}, err
		}
	}
	result, err := ledger.Finish(ctx, "sale.fulfilled")
	return posted, result, err
}
