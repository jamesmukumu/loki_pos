package stock

import (
	"context"
	"sort"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func eligibleBalances(ctx context.Context, doc models.StockDocument, line models.StockDocumentLine) ([]models.StockBalance, error) {
	branch, err := model.Query[models.Branch]().WhereEq("business_id", doc.BusinessID).WhereEq("id", doc.BranchID).First(ctx)
	if err != nil {
		return nil, err
	}
	q := db.Table("stock_balances as b").LeftJoin("inventory_lots as l", "l.id", "=", "b.lot_id").WhereEq("b.business_id", doc.BusinessID).WhereEq("b.branch_id", doc.BranchID).WhereEq("b.location_id", line.LocationID).WhereEq("b.variant_id", line.VariantID).WhereEq("b.bucket", "sellable").WhereRaw("b.quantity > b.reserved").WhereRaw("(b.lot_id = 0 OR (l.business_id = ? AND l.status = 'active' AND (l.expires_on = '' OR l.expires_on > ?)))", doc.BusinessID, Today(ctx, branch.Timezone)).OrderByRaw("CASE WHEN l.expires_on IS NULL OR l.expires_on = '' THEN '9999-12-31' ELSE l.expires_on END").OrderBy("b.id").Select("b.*")
	if line.LotID != 0 {
		q = q.WhereEq("b.lot_id", line.LotID)
	}
	if line.SerialID != 0 {
		q = q.WhereEq("b.serial_id", line.SerialID)
	}
	return q.Get[models.StockBalance](ctx)
}

func AllocateTransfer(ctx context.Context, userID, businessID, id, revision int64, key string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "transfers.allocate", initial.BranchID, "transfer.allocate:"+Ref(id), key, revision, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "transfer" || doc.Status != "pending_approval" {
			return Result{}, Conflict("INVALID_STATE", "Only an independently approved transfer can be allocated.")
		}
		if err := Approved(ctx, doc, "transfers.approve"); err != nil {
			return Result{}, err
		}
		lines, err := Lines(ctx, businessID, id)
		if err != nil {
			return Result{}, err
		}
		locations := []int64{}
		keys := []ValuationKey{}
		for _, line := range lines {
			locations = append(locations, line.LocationID)
			keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
		}
		if _, err := Prepare(ctx, actor, doc, locations, keys); err != nil {
			return Result{}, err
		}
		reservation := models.StockReservation{BusinessID: businessID, DocumentID: id, Purpose: "transfer", Status: "active", Revision: 1, ExpiresAt: time.Date(2037, 1, 1, 0, 0, 0, 0, time.UTC)}
		if err := model.Create(ctx, &reservation); err != nil {
			return Result{}, err
		}
		for _, line := range lines {
			remaining := line.Quantity
			balances, err := eligibleBalances(ctx, doc, line)
			if err != nil {
				return Result{}, err
			}
			for _, candidate := range balances {
				balance, err := model.Query[models.StockBalance]().WhereEq("id", candidate.ID).LockForUpdate().First(ctx)
				if err != nil {
					return Result{}, err
				}
				available := balance.Quantity.Sub(balance.Reserved)
				take := remaining
				if available.Cmp(take) < 0 {
					take = available
				}
				if take.Sign() <= 0 {
					continue
				}
				balance.Reserved = balance.Reserved.Add(take)
				balance.Revision++
				if err := model.Save(ctx, &balance); err != nil {
					return Result{}, err
				}
				allocation := models.StockReservationLine{BusinessID: businessID, ReservationID: reservation.ID, DocumentLineID: line.ID, BalanceID: balance.ID, Quantity: take, Remaining: take}
				if err := model.Create(ctx, &allocation); err != nil {
					return Result{}, err
				}
				remaining = remaining.Sub(take)
				if remaining.IsZero() {
					break
				}
			}
			if remaining.Sign() > 0 {
				return Result{}, Conflict("INSUFFICIENT_STOCK", "There is not enough eligible, unreserved stock to allocate this transfer.")
			}
		}
		return UpdateState(ctx, actor, &doc, "allocated", "transfer.allocated")
	})
}

type DispatchInput struct {
	Revision int64          `json:"revision"`
	Lines    []DispatchLine `json:"lines"`
}
type DispatchLine struct {
	ReservationLineID int64  `json:"reservation_line_id,string"`
	Quantity          string `json:"quantity"`
}

func DispatchTransfer(ctx context.Context, userID, businessID, id int64, key string, form DispatchInput) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "transfers.dispatch", initial.BranchID, "transfer.dispatch:"+Ref(id), key, form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, form.Revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "transfer" || (doc.Status != "allocated" && doc.Status != "partially_dispatched" && doc.Status != "partially_received") {
			return Result{}, Conflict("INVALID_STATE", "Allocate this transfer before dispatching its remaining goods.")
		}
		if err := Approved(ctx, doc, "transfers.approve"); err != nil {
			return Result{}, err
		}
		reservation, err := model.Query[models.StockReservation]().WhereEq("business_id", businessID).WhereEq("document_id", id).WhereEq("purpose", "transfer").WhereEq("status", "active").LockForUpdate().First(ctx)
		if err != nil {
			return Result{}, Conflict("RESERVATION_EXPIRED", "There is no active transfer reservation.")
		}
		reserved, err := model.Query[models.StockReservationLine]().WhereEq("business_id", businessID).WhereEq("reservation_id", reservation.ID).Where("remaining", ">", 0).OrderBy("balance_id").OrderBy("id").LockForUpdate().Get(ctx)
		if err != nil {
			return Result{}, err
		}
		selected := map[int64]numeric.Decimal{}
		if len(form.Lines) == 0 {
			for _, line := range reserved {
				selected[line.ID] = line.Remaining
			}
		} else {
			if len(form.Lines) > 500 {
				return Result{}, Invalid("Too many dispatch lines.")
			}
			for _, line := range form.Lines {
				if _, exists := selected[line.ReservationLineID]; exists {
					return Result{}, Invalid("Duplicate dispatch allocation.")
				}
				q, err := Q(line.Quantity)
				if err != nil || q.Sign() <= 0 {
					return Result{}, Invalid("Dispatch quantities must be positive.")
				}
				selected[line.ReservationLineID] = q
			}
		}
		locations := []int64{}
		keys := []ValuationKey{}
		sources := map[int64]models.StockDocumentLine{}
		for _, line := range reserved {
			if _, ok := selected[line.ID]; !ok {
				continue
			}
			source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("document_id", id).WhereEq("id", line.DocumentLineID).First(ctx)
			if err != nil {
				return Result{}, err
			}
			sources[source.ID] = source
			locations = append(locations, source.LocationID)
			keys = append(keys, ValuationKey{doc.BranchID, source.VariantID})
		}
		if len(selected) == 0 || len(locations) == 0 {
			return Result{}, Invalid("Select at least one remaining allocation.")
		}
		child := models.StockDocument{ID: NewID(ctx), BusinessID: businessID, Kind: "transfer_dispatch", Reference: "DISPATCH-" + Ref(NewID(ctx)), Status: "draft", BranchID: doc.BranchID, DestinationBranchID: doc.DestinationBranchID, LocationID: doc.LocationID, DestinationLocationID: doc.DestinationLocationID, ParentID: id, Revision: 1, CommercialRevision: 1, CreatedBy: actor.Membership.ID, Reason: doc.Reason, Currency: doc.Currency}
		if err := model.Create(ctx, &child); err != nil {
			return Result{}, err
		}
		ledger, err := Prepare(ctx, actor, child, locations, keys)
		if err != nil {
			return Result{}, err
		}
		if _, err := ledger.Start(ctx, "dispatch"); err != nil {
			return Result{}, err
		}
		processed := 0
		for _, r := range reserved {
			quantity, ok := selected[r.ID]
			if !ok {
				continue
			}
			processed++
			if quantity.Cmp(r.Remaining) > 0 {
				return Result{}, Conflict("RESERVATION_EXCEEDED", "Dispatch exceeds the remaining reservation.")
			}
			source := sources[r.DocumentLineID]
			balance, err := model.Query[models.StockBalance]().WhereEq("id", r.BalanceID).LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, err
			}
			if balance.LotID != 0 {
				lot, err := model.Find[models.InventoryLot](ctx, balance.LotID)
				if err != nil {
					return Result{}, err
				}
				branch, err := model.Find[models.Branch](ctx, doc.BranchID)
				if err != nil {
					return Result{}, err
				}
				if lot.Status != "active" || lot.ExpiresOn != "" && lot.ExpiresOn <= Today(ctx, branch.Timezone) {
					return Result{}, Conflict("LOT_UNAVAILABLE", "Allocated lot has expired or is recalled. Release and reallocate it.")
				}
			}
			line := source
			line.Model = models.StockDocumentLine{}.Model
			line.ID = NewID(ctx)
			line.DocumentID = child.ID
			line.SourceLineID = source.ID
			line.Quantity = quantity
			line.Completed = numeric.Decimal{}
			line.Accepted = numeric.Decimal{}
			line.Quarantined = numeric.Decimal{}
			line.Rejected = numeric.Decimal{}
			line.Cancelled = numeric.Decimal{}
			line.LotID = balance.LotID
			line.SerialID = balance.SerialID
			line.UnitCost = ledger.Average(doc.BranchID, source.VariantID)
			line.CreatedAt = time.Time{}
			line.UpdatedAt = time.Time{}
			if err := model.Create(ctx, &line); err != nil {
				return Result{}, err
			}
			balance.Reserved = balance.Reserved.Sub(quantity)
			value := ledger.IssueValue(doc.BranchID, source.VariantID, quantity)
			if err := ledger.Move(ctx, &balance, quantity.Neg(), value.Neg(), 0); err != nil {
				return Result{}, err
			}
			transit, err := ledger.Balance(ctx, source.VariantID, doc.BranchID, 0, id, balance.LotID, balance.SerialID, "transit")
			if err != nil {
				return Result{}, err
			}
			if err := ledger.Move(ctx, &transit, quantity, value, 0); err != nil {
				return Result{}, err
			}
			allocation := models.StockAllocation{BusinessID: businessID, DocumentLineID: line.ID, SourceLineID: source.ID, BalanceID: transit.ID, Quantity: quantity, Value: value, LotID: balance.LotID, SerialID: balance.SerialID, TrackingKey: balance.TrackingKey}
			if err := model.Create(ctx, &allocation); err != nil {
				return Result{}, err
			}
			if err := SetCustody(ctx, businessID, balance.SerialID, 0, id, "transit", "in_transit"); err != nil {
				return Result{}, err
			}
			r.Remaining = r.Remaining.Sub(quantity)
			if err := model.Save(ctx, &r); err != nil {
				return Result{}, err
			}
			source.Completed = source.Completed.Add(quantity)
			if err := model.Save(ctx, &source); err != nil {
				return Result{}, err
			}
			sources[source.ID] = source
		}
		if processed != len(selected) {
			return Result{}, auth.DenyAsNotFound()
		}
		remaining, err := model.Query[models.StockReservationLine]().WhereEq("reservation_id", reservation.ID).Where("remaining", ">", 0).Count(ctx)
		if err != nil {
			return Result{}, err
		}
		if remaining == 0 {
			reservation.Status = "consumed"
			if err := model.Save(ctx, &reservation); err != nil {
				return Result{}, err
			}
		}
		if err := refreshTransferState(ctx, &doc); err != nil {
			return Result{}, err
		}
		return ledger.Finish(ctx, "transfer.dispatched")
	})
}

type TransferReceiptInput struct {
	Revision int64                 `json:"revision"`
	Lines    []TransferReceiptLine `json:"lines"`
	Reason   string                `json:"reason"`
}
type TransferReceiptLine struct {
	AllocationID int64  `json:"allocation_id,string"`
	Accepted     string `json:"accepted"`
	Quarantined  string `json:"quarantined"`
}

func ReceiveTransfer(ctx context.Context, userID, businessID, id int64, key string, form TransferReceiptInput) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	return Change(ctx, userID, businessID, "transfers.receive", initial.DestinationBranchID, "transfer.receive:"+Ref(id), key, form, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, form.Revision); err != nil {
			return Result{}, err
		}
		if doc.Kind != "transfer" || (doc.Status != "in_transit" && doc.Status != "partially_dispatched" && doc.Status != "partially_received") {
			return Result{}, Conflict("INVALID_STATE", "This transfer has no receivable dispatch.")
		}
		if len(form.Lines) == 0 || len(form.Lines) > 500 {
			return Result{}, Invalid("Select between 1 and 500 dispatch allocations.")
		}
		child := models.StockDocument{ID: NewID(ctx), BusinessID: businessID, Kind: "transfer_receipt", Reference: "TRANSFER-RECEIPT-" + Ref(NewID(ctx)), Status: "draft", BranchID: doc.DestinationBranchID, DestinationBranchID: doc.BranchID, LocationID: doc.DestinationLocationID, ParentID: id, Revision: 1, CommercialRevision: 1, CreatedBy: actor.Membership.ID, Reason: form.Reason, Currency: doc.Currency}
		if len(child.Reason) < 3 {
			child.Reason = "Transfer delivery received"
		}
		if err := model.Create(ctx, &child); err != nil {
			return Result{}, err
		}
		keys := []ValuationKey{}
		sourceLines, err := Lines(ctx, businessID, id)
		if err != nil {
			return Result{}, err
		}
		sources := map[int64]models.StockDocumentLine{}
		for _, line := range sourceLines {
			sources[line.ID] = line
			keys = append(keys, ValuationKey{doc.BranchID, line.VariantID}, ValuationKey{doc.DestinationBranchID, line.VariantID})
		}
		ledger, err := Prepare(ctx, actor, child, []int64{doc.DestinationLocationID}, keys)
		if err != nil {
			return Result{}, err
		}
		if _, err := ledger.Start(ctx, "receive"); err != nil {
			return Result{}, err
		}
		sort.Slice(form.Lines, func(i, j int) bool { return form.Lines[i].AllocationID < form.Lines[j].AllocationID })
		seen := map[int64]bool{}
		for _, input := range form.Lines {
			if seen[input.AllocationID] {
				return Result{}, Invalid("Duplicate dispatch allocation.")
			}
			seen[input.AllocationID] = true
			allocation, err := model.Query[models.StockAllocation]().WhereEq("business_id", businessID).WhereEq("id", input.AllocationID).LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
			source, ok := sources[allocation.SourceLineID]
			if !ok {
				return Result{}, auth.DenyAsNotFound()
			}
			accepted, err := Q(input.Accepted)
			if err != nil {
				return Result{}, err
			}
			if input.Quarantined == "" {
				input.Quarantined = "0"
			}
			quarantined, err := Q(input.Quarantined)
			if err != nil {
				return Result{}, err
			}
			quantity := accepted.Add(quarantined)
			remaining := allocation.Quantity.Sub(allocation.Received).Sub(allocation.Lost)
			if accepted.Sign() < 0 || quarantined.Sign() < 0 || quantity.Sign() <= 0 || quantity.Cmp(remaining) > 0 {
				return Result{}, Conflict("OVER_RECEIPT", "Receipt exceeds the dispatch's outstanding quantity.")
			}
			value := quantity.Mul(allocation.Value.Sub(allocation.ReceivedValue).Sub(allocation.LostValue)).Div(remaining, 8)
			if quantity.Equal(remaining) {
				value = allocation.Value.Sub(allocation.ReceivedValue).Sub(allocation.LostValue)
			}
			transit, err := model.Query[models.StockBalance]().WhereEq("id", allocation.BalanceID).WhereEq("business_id", businessID).WhereEq("transit_id", id).LockForUpdate().First(ctx)
			if err != nil {
				return Result{}, auth.DenyAsNotFound()
			}
			if err := ledger.Move(ctx, &transit, quantity.Neg(), value.Neg(), 0); err != nil {
				return Result{}, err
			}
			acceptedValue := value.Mul(accepted).Div(quantity, 8)
			bucket := "sellable"
			if allocation.LotID != 0 {
				lot, err := model.Find[models.InventoryLot](ctx, allocation.LotID)
				if err != nil {
					return Result{}, err
				}
				if lot.Status != "active" {
					bucket = "recalled"
				}
				if lot.ExpiresOn != "" && lot.ExpiresOn <= ledger.Journal.BusinessDate {
					bucket = "expired"
				}
			}
			if accepted.Sign() > 0 {
				balance, err := ledger.Balance(ctx, source.VariantID, doc.DestinationBranchID, doc.DestinationLocationID, 0, allocation.LotID, allocation.SerialID, bucket)
				if err != nil {
					return Result{}, err
				}
				if err := ledger.Move(ctx, &balance, accepted, acceptedValue, 0); err != nil {
					return Result{}, err
				}
			}
			if quarantined.Sign() > 0 {
				balance, err := ledger.Balance(ctx, source.VariantID, doc.DestinationBranchID, doc.DestinationLocationID, 0, allocation.LotID, allocation.SerialID, "quarantine")
				if err != nil {
					return Result{}, err
				}
				if err := ledger.Move(ctx, &balance, quarantined, value.Sub(acceptedValue), 0); err != nil {
					return Result{}, err
				}
				bucket = "quarantine"
			}
			if err := SetCustody(ctx, businessID, allocation.SerialID, doc.DestinationLocationID, 0, bucket, "on_hand"); err != nil {
				return Result{}, err
			}
			allocation.Received = allocation.Received.Add(quantity)
			allocation.ReceivedValue = allocation.ReceivedValue.Add(value)
			if err := model.Save(ctx, &allocation); err != nil {
				return Result{}, err
			}
			source.Accepted = source.Accepted.Add(accepted)
			source.Quarantined = source.Quarantined.Add(quarantined)
			if err := model.Save(ctx, &source); err != nil {
				return Result{}, err
			}
			sources[source.ID] = source
			line := models.StockDocumentLine{BusinessID: businessID, DocumentID: child.ID, VariantID: source.VariantID, ConversionID: source.ConversionID, Factor: source.Factor, Quantity: quantity, Accepted: accepted, Quarantined: quarantined, SourceLineID: allocation.DocumentLineID, LocationID: doc.DestinationLocationID, LotID: allocation.LotID, SerialID: allocation.SerialID, UnitCost: value.Div(quantity, 8), SKU: source.SKU, Name: source.Name, Bucket: bucket}
			if err := model.Create(ctx, &line); err != nil {
				return Result{}, err
			}
		}
		if err := refreshTransferState(ctx, &doc); err != nil {
			return Result{}, err
		}
		return ledger.Finish(ctx, "transfer.received")
	})
}

func refreshTransferState(ctx context.Context, doc *models.StockDocument) error {
	lines, err := Lines(ctx, doc.BusinessID, doc.ID)
	if err != nil {
		return err
	}
	outstanding, undispatched, received := false, false, false
	for _, line := range lines {
		if line.Completed.Cmp(line.Quantity.Sub(line.Cancelled)) < 0 {
			undispatched = true
		}
		if line.Completed.Sub(line.Accepted).Sub(line.Quarantined).Sub(line.Cancelled).Sign() > 0 {
			outstanding = true
		}
		if line.Accepted.Add(line.Quarantined).Sign() > 0 {
			received = true
		}
	}
	doc.Status = "in_transit"
	if undispatched {
		doc.Status = "partially_dispatched"
	}
	if received && (outstanding || undispatched) {
		doc.Status = "partially_received"
	}
	if !outstanding && !undispatched {
		doc.Status = "received"
	}
	doc.Revision++
	return model.Save(ctx, doc)
}

func CancelDocument(ctx context.Context, userID, businessID, id, revision int64, key, reason string) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	initial, err := Document(ctx, businessID, id, false)
	if err != nil {
		return Result{}, err
	}
	permission := createPermissions[initial.Kind]
	if initial.Kind == "transfer" {
		permission = "transfers.allocate"
	}
	if permission == "" || initial.Kind == "count" {
		return Result{}, Invalid("Use this workflow's specific cancellation action.")
	}
	return Change(ctx, userID, businessID, permission, initial.BranchID, "document.cancel:"+Ref(id), key, struct {
		Revision int64
		Reason   string
	}{revision, reason}, func(ctx context.Context, actor models.WorkspaceAccess) (Result, error) {
		doc, err := Document(ctx, businessID, id, true)
		if err != nil {
			return Result{}, err
		}
		if err := Revision(doc, revision); err != nil {
			return Result{}, err
		}
		if len(reason) < 3 {
			return Result{}, Invalid("Give a cancellation reason.")
		}
		if doc.Status == "posted" || doc.Status == "received" || doc.Status == "closed" || doc.Status == "cancelled" {
			return Result{}, Conflict("INVALID_STATE", "Posted and completed documents cannot be deleted or cancelled.")
		}
		if doc.Kind == "transfer" {
			lines, err := Lines(ctx, businessID, id)
			if err != nil {
				return Result{}, err
			}
			for _, line := range lines {
				if line.Completed.Sign() > 0 {
					return Result{}, Conflict("TRANSFER_DISPATCHED", "Dispatched goods need a linked reverse transfer; do not cancel their custody.")
				}
			}
			locations := []int64{}
			keys := []ValuationKey{}
			for _, line := range lines {
				locations = append(locations, line.LocationID)
				keys = append(keys, ValuationKey{doc.BranchID, line.VariantID})
			}
			if _, err := Prepare(ctx, actor, doc, locations, keys); err != nil {
				return Result{}, err
			}
			reservations, err := model.Query[models.StockReservation]().WhereEq("business_id", businessID).WhereEq("document_id", id).WhereEq("status", "active").LockForUpdate().Get(ctx)
			if err != nil {
				return Result{}, err
			}
			for _, reservation := range reservations {
				rows, err := model.Query[models.StockReservationLine]().WhereEq("reservation_id", reservation.ID).OrderBy("balance_id").LockForUpdate().Get(ctx)
				if err != nil {
					return Result{}, err
				}
				for _, row := range rows {
					balance, err := model.Query[models.StockBalance]().WhereEq("id", row.BalanceID).LockForUpdate().First(ctx)
					if err != nil {
						return Result{}, err
					}
					balance.Reserved = balance.Reserved.Sub(row.Remaining)
					if balance.Reserved.Sign() < 0 {
						return Result{}, Conflict("RESERVATION_CONFLICT", "Reservation balance needs reconciliation.")
					}
					balance.Revision++
					if err := model.Save(ctx, &balance); err != nil {
						return Result{}, err
					}
					row.Remaining = numeric.Decimal{}
					if err := model.Save(ctx, &row); err != nil {
						return Result{}, err
					}
				}
				reservation.Status = "cancelled"
				if err := model.Save(ctx, &reservation); err != nil {
					return Result{}, err
				}
			}
		} else if doc.Status != "draft" && doc.Status != "pending_approval" {
			return Result{}, Conflict("INVALID_STATE", "Cancel only drafts or pending documents; issued orders use close-out.")
		}
		doc.Reason = reason
		return UpdateState(ctx, actor, &doc, "cancelled", "inventory.document_cancelled")
	})
}
