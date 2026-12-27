package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type InventoryUnit struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Dimension  string    `json:"dimension"`
	Precision  int       `json:"precision"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *InventoryUnit) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (InventoryUnit) TableName() string { return "inventory_units" }
