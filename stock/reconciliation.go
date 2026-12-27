package stock

import (
	"app/models"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

type Reconciliation struct {
	BusinessID int64    `json:"business_id,string"`
	Balances   int      `json:"balances_checked"`
	Valuations int      `json:"valuations_checked"`
	Mismatches []string `json:"mismatches"`
}
type totals struct {
	Quantity numeric.Decimal
	Value    numeric.Decimal
}

func Reconcile(ctx context.Context, businessID int64) (Reconciliation, error) {
	report := Reconciliation{BusinessID: businessID, Mismatches: []string{}}
	for balances, err := range model.Query[models.StockBalance]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return report, err
		}
		for _, balance := range balances {
			sum, err := db.Table("stock_entries").WhereEq("business_id", businessID).WhereEq("variant_id", balance.VariantID).WhereEq("branch_id", balance.BranchID).WhereEq("location_id", balance.LocationID).WhereEq("transit_id", balance.TransitID).WhereEq("tracking_key", balance.TrackingKey).WhereEq("bucket", balance.Bucket).SelectRaw("COALESCE(SUM(quantity), 0) AS quantity, COALESCE(SUM(value), 0) AS value").First[totals](ctx)
			if err != nil {
				return report, err
			}
			report.Balances++
			if !sum.Quantity.Equal(balance.Quantity) || !sum.Value.Equal(balance.Value) || balance.Reserved.Sign() < 0 || balance.Quantity.Sub(balance.Reserved).Sign() < 0 {
				if len(report.Mismatches) < 100 {
					report.Mismatches = append(report.Mismatches, "balance:"+Ref(balance.ID))
				}
			}
		}
	}
	for values, err := range model.Query[models.BranchValuation]().WhereEq("business_id", businessID).OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return report, err
		}
		for _, value := range values {
			sum, err := db.Table("stock_entries").WhereEq("business_id", businessID).WhereEq("branch_id", value.BranchID).WhereEq("variant_id", value.VariantID).SelectRaw("COALESCE(SUM(quantity), 0) AS quantity, COALESCE(SUM(value), 0) AS value").First[totals](ctx)
			if err != nil {
				return report, err
			}
			report.Valuations++
			if !sum.Quantity.Equal(value.Quantity) || !sum.Value.Equal(value.Value) {
				if len(report.Mismatches) < 100 {
					report.Mismatches = append(report.Mismatches, "valuation:"+Ref(value.ID))
				}
			}
		}
	}
	return report, nil
}
