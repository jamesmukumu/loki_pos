package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type SupplierProduct struct {
	model.Model
	ID            int64           `json:"id,string"`
	BusinessID    int64           `json:"business_id,string"`
	SupplierID    int64           `json:"supplier_id,string"`
	VariantID     int64           `json:"variant_id,string"`
	SupplierSKU   string          `json:"supplier_sku"`
	ConversionID  int64           `json:"conversion_id,string"`
	UnitCost      numeric.Decimal `json:"-"`
	MOQ           numeric.Decimal `json:"moq"`
	OrderMultiple numeric.Decimal `json:"order_multiple"`
	LeadTimeDays  int             `json:"lead_time_days"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (record *SupplierProduct) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (SupplierProduct) TableName() string { return "supplier_products" }
