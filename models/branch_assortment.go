package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type BranchAssortment struct {
	model.Model
	ID           int64           `json:"id,string"`
	BusinessID   int64           `json:"business_id,string"`
	BranchID     int64           `json:"branch_id,string"`
	VariantID    int64           `json:"variant_id,string"`
	Enabled      bool            `json:"enabled"`
	Minimum      numeric.Decimal `json:"minimum"`
	Maximum      numeric.Decimal `json:"maximum"`
	SafetyStock  numeric.Decimal `json:"safety_stock"`
	SupplierID   int64           `json:"supplier_id,string"`
	LeadTimeDays int             `json:"lead_time_days"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

func (record *BranchAssortment) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (BranchAssortment) TableName() string { return "branch_assortments" }
