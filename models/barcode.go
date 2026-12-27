package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type Barcode struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	VariantID    int64     `json:"variant_id,string"`
	Value        string    `json:"value"`
	Format       string    `json:"format"`
	LookupKey    string    `json:"lookup_key"`
	ConversionID int64     `json:"conversion_id,string"`
	Version      int64     `json:"version,string"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (record *Barcode) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (Barcode) TableName() string { return "barcodes" }
