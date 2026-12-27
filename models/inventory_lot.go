package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type InventoryLot struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	VariantID     int64     `json:"variant_id,string"`
	Code          string    `json:"code"`
	ExpiresOn     string    `json:"expires_on"`
	SupplierID    int64     `json:"supplier_id,string"`
	ReceiptLineID int64     `json:"receipt_line_id,string"`
	Status        string    `json:"status"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (record *InventoryLot) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (InventoryLot) TableName() string { return "inventory_lots" }
