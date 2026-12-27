package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type BranchValuation struct {
	model.Model
	ID         int64           `json:"id,string"`
	BusinessID int64           `json:"business_id,string"`
	BranchID   int64           `json:"branch_id,string"`
	VariantID  int64           `json:"variant_id,string"`
	Quantity   numeric.Decimal `json:"quantity"`
	Value      numeric.Decimal `json:"-"`
	Revision   int64           `json:"revision,string"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (record *BranchValuation) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (BranchValuation) TableName() string { return "branch_valuations" }
