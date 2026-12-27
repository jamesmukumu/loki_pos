package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type UnitConversion struct {
	model.Model
	ID         int64           `json:"id,string"`
	BusinessID int64           `json:"business_id,string"`
	VariantID  int64           `json:"variant_id,string"`
	Code       string          `json:"code"`
	UnitID     int64           `json:"unit_id,string"`
	Factor     numeric.Decimal `json:"factor"`
	Version    int64           `json:"version,string"`
	Status     string          `json:"status"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (record *UnitConversion) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (UnitConversion) TableName() string { return "unit_conversions" }
