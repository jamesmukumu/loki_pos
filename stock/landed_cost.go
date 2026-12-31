package stock

import (
	"app/models"
	"context"
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type LandedCostInput struct {
	ReceiptLineID   int64  `json:"receipt_line_id,string"`
	Amount          string `json:"amount"`
	SourceReference string `json:"source_reference"`
	Reason          string `json:"reason"`
}

func CorrectLandedCost(ctx context.Context, userID, businessID int64, key string, f LandedCostInput) (Result, error) {
	if err := RequireKey(key); err != nil {
		return Result{}, err
	}
	amount, err := Cost(f.Amount)
	if err != nil || amount.Sign() <= 0 || len(f.Reason) < 3 || len(f.Reason) > 255 || len(f.SourceReference) < 3 || len(f.SourceReference) > 100 {
		return Result{}, Invalid("Enter a positive added cost, unique source reference and reason.")
	}
	return Change(ctx, userID, businessID, "supplier_finance.post", 0, "landed_cost.correct", key, f, func(ctx context.Context, a models.WorkspaceAccess) (Result, error) {
		if !a.Can("inventory.cost.view", 0) {
			return Result{}, auth.Deny("Business-wide cost permission is required for a historical cost correction.")
		}
		if _, err := model.Query[models.Business]().WhereEq("id", businessID).LockForUpdate().First(ctx); err != nil {
			return Result{}, err
		}
		source, err := model.Query[models.StockDocumentLine]().WhereEq("business_id", businessID).WhereEq("id", f.ReceiptLineID).First(ctx)
		if err != nil {
			return Result{}, err
		}
		receipt, err := Document(ctx, businessID, source.DocumentID, true)
		if err != nil {
			return Result{}, err
		}
		if receipt.Kind != "goods_receipt" || receipt.Status != "posted" {
			return Result{}, Invalid("Choose a posted goods receipt line.")
		}
		received := source.Accepted.Add(source.Quarantined)
		if received.Sign() <= 0 {
			return Result{}, Invalid("This line contains no owned receipt quantities.")
		}
		shares, err := ReceiptShares(ctx, businessID, source.ID, source.VariantID)
		if err != nil {
			return Result{}, err
		}
		origin := numeric.Decimal{}
		for _, s := range shares {
			origin = origin.Add(s.Origin)
		}
		if origin.Sub(received).Cmp(numeric.MustParse("0.000001")) > 0 {
			return Result{}, Conflict("PROVENANCE_CONFLICT", "Receipt attribution does not reconcile. Investigate before correcting cost.")
		}
		doc := models.StockDocument{BusinessID: businessID, Kind: "landed_cost", Reference: "LC-" + Ref(NewID(ctx)), Status: "draft", Revision: 1, BranchID: receipt.BranchID, ParentID: receipt.ID, Reason: f.Reason, CreatedBy: a.Membership.ID, UpdatedBy: a.Membership.ID, Currency: a.Business.Currency}
		if err := model.Create(ctx, &doc); err != nil {
			return Result{}, err
		}
		correction := models.LandedCostCorrection{BusinessID: businessID, ReceiptLineID: source.ID, DocumentID: doc.ID, SourceReference: f.SourceReference, Amount: amount, Reason: f.Reason}
		if err := model.Create(ctx, &correction); err != nil {
			return Result{}, err
		}
		keys := []ValuationKey{}
		locations := []int64{}
		branches := map[int64]bool{receipt.BranchID: true}
		for _, s := range shares {
			branches[s.BranchID] = true
			if s.BalanceID != 0 {
				balance, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("id", s.BalanceID).First(ctx)
				if err != nil {
					return Result{}, err
				}
				keys = append(keys, ValuationKey{balance.BranchID, balance.VariantID})
				locations = append(locations, balance.LocationID)
			}
		}
		for branchID := range branches {
			branch, err := model.Query[models.Branch]().WhereEq("business_id", businessID).WhereEq("id", branchID).First(ctx)
			if err != nil {
				return Result{}, err
			}
			if err := CheckPeriod(ctx, businessID, branchID, Today(ctx, branch.Timezone)); err != nil {
				return Result{}, err
			}
		}
		ledger, err := Prepare(ctx, a, doc, locations, keys)
		if err != nil {
			return Result{}, err
		}
		if _, err := ledger.Start(ctx, "correct_cost"); err != nil {
			return Result{}, err
		}
		allocated := numeric.Decimal{}
		for index, s := range shares {
			value := amount.Mul(s.Origin).Div(received, 8)
			if index == len(shares)-1 && origin.Sub(received).Abs().Cmp(numeric.MustParse("0.000001")) <= 0 {
				value = amount.Sub(allocated)
			}
			allocated = allocated.Add(value)
			row := models.LandedCostAllocation{BusinessID: businessID, CorrectionID: correction.ID, BranchID: s.BranchID, VariantID: source.VariantID, BalanceID: s.BalanceID, FulfillmentID: s.FulfillmentID, Quantity: s.Quantity, Value: value, BusinessDate: ledger.Journal.BusinessDate, Kind: "sale"}
			if s.BalanceID != 0 {
				row.Kind = "stock"
				balance, err := model.Query[models.StockBalance]().WhereEq("business_id", businessID).WhereEq("id", s.BalanceID).LockForUpdate().First(ctx)
				if err != nil {
					return Result{}, err
				}
				if err := ledger.Move(ctx, &balance, numeric.Decimal{}, value, source.ID); err != nil {
					return Result{}, err
				}
				if s.AllocationID != 0 {
					allocation, err := model.Query[models.StockAllocation]().WhereEq("business_id", businessID).WhereEq("id", s.AllocationID).LockForUpdate().First(ctx)
					if err != nil {
						return Result{}, err
					}
					allocation.Value = allocation.Value.Add(value)
					if err := model.Save(ctx, &allocation); err != nil {
						return Result{}, err
					}
				}
			}
			if err := model.Create(ctx, &row); err != nil {
				return Result{}, err
			}
		}
		residual := amount.Sub(allocated)
		if residual.Sign() < 0 {
			return Result{}, Conflict("PROVENANCE_CONFLICT", "Cost allocations exceeded the source amount.")
		}
		if residual.Sign() > 0 {
			loss := models.LandedCostAllocation{BusinessID: businessID, CorrectionID: correction.ID, BranchID: receipt.BranchID, VariantID: source.VariantID, Kind: "loss", Value: residual, BusinessDate: ledger.Journal.BusinessDate}
			if err := model.Create(ctx, &loss); err != nil {
				return Result{}, err
			}
		}
		return ledger.Finish(ctx, "inventory.landed_cost_posted")
	})
}
func ReturnCostCorrections(ctx context.Context, businessID, fulfillmentID int64, quantity numeric.Decimal) (numeric.Decimal, error) {
	rows, err := model.Query[models.LandedCostAllocation]().WhereEq("business_id", businessID).WhereEq("fulfillment_id", fulfillmentID).WhereEq("kind", "sale").OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return numeric.Decimal{}, err
	}
	total := numeric.Decimal{}
	for _, row := range rows {
		after := row.Returned.Add(quantity)
		if after.Cmp(row.Quantity) > 0 {
			return numeric.Decimal{}, Conflict("COST_CORRECTION_CONFLICT", "Return exceeds the outstanding corrected quantity.")
		}
		value := row.Value.Mul(after).Div(row.Quantity, 8).Sub(row.ReturnedValue)
		row.Returned = after
		row.ReturnedValue = row.ReturnedValue.Add(value)
		total = total.Add(value)
		if err := model.Save(ctx, &row); err != nil {
			return numeric.Decimal{}, err
		}
	}
	return total, nil
}
