package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type InventorySerial struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	VariantID     int64     `json:"variant_id,string"`
	Code          string    `json:"code"`
	LocationID    int64     `json:"location_id,string"`
	TransitID     int64     `json:"transit_id,string"`
	Bucket        string    `json:"bucket"`
	Status        string    `json:"status"`
	ReceiptLineID int64     `json:"receipt_line_id,string"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (record *InventorySerial) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (InventorySerial) TableName() string { return "inventory_serials" }
