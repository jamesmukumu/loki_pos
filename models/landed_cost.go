package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type LandedCostCorrection struct {
	model.Model
	ID              int64           `json:"id,string"`
	BusinessID      int64           `json:"business_id,string"`
	SourceReference string          `json:"source_reference"`
	ReceiptLineID   int64           `json:"receipt_line_id,string"`
	DocumentID      int64           `json:"document_id,string"`
	Amount          numeric.Decimal `json:"amount"`
	Reason          string          `json:"reason"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (*LandedCostCorrection) TableName() string { return "landed_cost_corrections" }
func (r *LandedCostCorrection) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type LandedCostAllocation struct {
	model.Model
	ID            int64           `json:"id,string"`
	BusinessID    int64           `json:"business_id,string"`
	CorrectionID  int64           `json:"correction_id,string"`
	BranchID      int64           `json:"branch_id,string"`
	VariantID     int64           `json:"variant_id,string"`
	BalanceID     int64           `json:"balance_id,string"`
	FulfillmentID int64           `json:"fulfillment_id,string"`
	Kind          string          `json:"kind"`
	Quantity      numeric.Decimal `json:"quantity"`
	Returned      numeric.Decimal `json:"returned"`
	Value         numeric.Decimal `json:"-"`
	ReturnedValue numeric.Decimal `json:"-"`
	BusinessDate  string          `json:"business_date"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (*LandedCostAllocation) TableName() string { return "landed_cost_allocations" }
func (r *LandedCostAllocation) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
