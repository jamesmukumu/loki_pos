package stock

import (
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type receiptPool struct {
	Quantity numeric.Decimal
	Origin   numeric.Decimal
}
type issuedShare struct {
	Quantity  numeric.Decimal
	Origin    numeric.Decimal
	Remaining numeric.Decimal
}
type ReceiptShare struct {
	AllocationID  int64
	BalanceID     int64
	FulfillmentID int64
	BranchID      int64
	Quantity      numeric.Decimal
	Origin        numeric.Decimal
}

// Replay follows the same physical weighted-average pools and fixed dispatch allocations as posting.
func ReceiptShares(ctx context.Context, businessID, receiptLineID, variantID int64) ([]ReceiptShare, error) {
	type movement struct {
		models.StockEntry
		Kind       string
		DocumentID int64
	}
	entries, err := db.Table("stock_entries as e").Join("stock_journals as j", "j.id", "=", "e.journal_id").Join("stock_documents as d", "d.id", "=", "j.document_id").WhereEq("e.business_id", businessID).WhereEq("j.business_id", businessID).WhereEq("e.variant_id", variantID).OrderBy("j.id").OrderBy("e.id").Select("e.*", "d.kind", "d.id as document_id").Get[movement](ctx)
	if err != nil {
		return nil, err
	}
	lines, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("variant_id", variantID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	byID := map[int64]models.StockDocumentLine{}
	byDoc := map[int64][]models.StockDocumentLine{}
	for _, line := range lines {
		byID[line.ID] = line
		byDoc[line.DocumentID] = append(byDoc[line.DocumentID], line)
	}
	allocations, err := model.Query[models.StockAllocation]().WhereEq("business_id", businessID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	allocationByID := map[int64]models.StockAllocation{}
	for _, a := range allocations {
		allocationByID[a.ID] = a
	}
	physical := map[int64]receiptPool{}
	transit := map[string]receiptPool{}
	issued := map[int64]issuedShare{}
	dispatch := map[int64]issuedShare{}
	journalID := int64(0)
	pending := receiptPool{}
	negativeIndex := 0
	for _, e := range entries {
		if e.JournalID != journalID {
			journalID = e.JournalID
			pending = receiptPool{}
			negativeIndex = 0
		}
		if e.Quantity.IsZero() {
			continue
		}
		transitKey := Ref(e.TransitID) + ":" + e.TrackingKey
		pool := physical[e.BranchID]
		if e.TransitID != 0 {
			pool = transit[transitKey]
		}
		if e.Quantity.Sign() < 0 {
			quantity := e.Quantity.Abs()
			origin := numeric.Decimal{}
			if pool.Quantity.Sign() > 0 {
				origin = pool.Origin.Mul(quantity).Div(pool.Quantity, 12)
			}
			docLines := byDoc[e.DocumentID]
			if e.TransitID != 0 && negativeIndex < len(docLines) {
				source := docLines[negativeIndex].SourceLineID
				if e.Kind == "transfer_loss" {
					source = allocationByID[source].DocumentLineID
				}
				if s, ok := dispatch[source]; ok && s.Quantity.Sign() > 0 {
					origin = s.Origin.Mul(quantity).Div(s.Quantity, 12)
				}
			}
			pool.Quantity = pool.Quantity.Sub(quantity)
			pool.Origin = pool.Origin.Sub(origin)
			if pool.Quantity.IsZero() {
				origin = origin.Add(pool.Origin)
				pool.Origin = numeric.Decimal{}
			}
			pending.Quantity = pending.Quantity.Add(quantity)
			pending.Origin = pending.Origin.Add(origin)
			if e.Kind == "sale_fulfillment" {
				issued[e.ReceiptLineID] = issuedShare{Quantity: quantity, Origin: origin, Remaining: origin}
			}
			if e.Kind == "transfer_dispatch" && e.TransitID == 0 && negativeIndex < len(docLines) {
				dispatch[docLines[negativeIndex].ID] = issuedShare{Quantity: quantity, Origin: origin, Remaining: origin}
			}
			negativeIndex++
		} else {
			origin := numeric.Decimal{}
			if e.ReceiptLineID == receiptLineID {
				origin = e.Quantity
			} else if e.Kind == "sale_return" {
				source := byID[e.ReceiptLineID].SourceLineID
				s := issued[source]
				if s.Quantity.Sign() > 0 {
					origin = s.Origin.Mul(e.Quantity).Div(s.Quantity, 12)
					s.Remaining = s.Remaining.Sub(origin)
					issued[source] = s
				}
			} else if pending.Quantity.Sign() > 0 {
				origin = pending.Origin.Mul(e.Quantity).Div(pending.Quantity, 12)
				pending.Quantity = pending.Quantity.Sub(e.Quantity)
				pending.Origin = pending.Origin.Sub(origin)
			}
			pool.Quantity = pool.Quantity.Add(e.Quantity)
			pool.Origin = pool.Origin.Add(origin)
		}
		if e.TransitID != 0 {
			transit[transitKey] = pool
		} else {
			physical[e.BranchID] = pool
		}
	}
	balances, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("variant_id", variantID).Where("quantity", ">", 0).OrderBy("branch_id").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	result := []ReceiptShare{}
	for _, b := range balances {
		if b.TransitID != 0 {
			continue
		}
		pool := physical[b.BranchID]
		if b.TransitID != 0 {
			pool = transit[Ref(b.TransitID)+":"+b.TrackingKey]
		}
		if pool.Quantity.Sign() <= 0 || pool.Origin.Sign() <= 0 {
			continue
		}
		origin := pool.Origin.Mul(b.Quantity).Div(pool.Quantity, 12)
		result = append(result, ReceiptShare{BalanceID: b.ID, BranchID: b.BranchID, Quantity: b.Quantity, Origin: origin})
	}
	balanceByID := map[int64]models.StockBalance{}
	for _, b := range balances {
		balanceByID[b.ID] = b
	}
	for _, allocation := range allocations {
		q := allocation.Quantity.Sub(allocation.Received).Sub(allocation.Lost)
		if q.Sign() <= 0 {
			continue
		}
		share, ok := dispatch[allocation.DocumentLineID]
		if !ok || share.Quantity.Sign() <= 0 {
			continue
		}
		origin := share.Origin.Mul(q).Div(share.Quantity, 12)
		if origin.Sign() <= 0 {
			continue
		}
		balance, ok := balanceByID[allocation.BalanceID]
		if !ok {
			return nil, Conflict("PROVENANCE_CONFLICT", "An outstanding dispatch has no transit balance.")
		}
		result = append(result, ReceiptShare{BalanceID: balance.ID, AllocationID: allocation.ID, BranchID: balance.BranchID, Quantity: q, Origin: origin})
	}
	fulfillments, err := model.Query[models.SaleFulfillment]().WhereEq("business_id", businessID).OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	for _, f := range fulfillments {
		s, ok := issued[f.StockLineID]
		if !ok || s.Remaining.Sign() <= 0 {
			continue
		}
		source := byID[f.StockLineID]
		doc, err := Document(ctx, businessID, source.DocumentID, false)
		if err != nil {
			return nil, err
		}
		result = append(result, ReceiptShare{FulfillmentID: f.ID, BranchID: doc.BranchID, Quantity: f.Quantity.Sub(f.Returned), Origin: s.Remaining})
	}
	return result, nil
}
