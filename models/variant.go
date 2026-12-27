package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type Variant struct {
	model.Model
	ABCGrade     string    `json:"abc_grade"`
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	ProductID    int64     `json:"product_id,string"`
	Name         string    `json:"name"`
	SKU          string    `json:"sku"`
	Attributes   string    `json:"attributes"`
	BaseUnitID   int64     `json:"base_unit_id,string"`
	Tracking     string    `json:"tracking"`
	StockTracked bool      `json:"stock_tracked"`
	Status       string    `json:"status"`
	Revision     int64     `json:"revision,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (record *Variant) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (Variant) TableName() string { return "variants" }
