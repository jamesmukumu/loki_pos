package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type BarcodeParser struct {
	model.Model
	ID             int64     `json:"id,string"`
	BusinessID     int64     `json:"business_id,string"`
	Name           string    `json:"name"`
	Prefix         string    `json:"prefix"`
	VariantStart   int       `json:"variant_start"`
	VariantLength  int       `json:"variant_length"`
	QuantityStart  int       `json:"quantity_start"`
	QuantityLength int       `json:"quantity_length"`
	DecimalPlaces  int       `json:"decimal_places"`
	Mode           string    `json:"mode"`
	Fixtures       string    `json:"fixtures"`
	Enabled        bool      `json:"enabled"`
	Revision       int64     `json:"revision,string"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (record *BarcodeParser) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (BarcodeParser) TableName() string { return "barcode_parsers" }
