package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type Product struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	CategoryID  int64     `json:"category_id,string"`
	BrandID     int64     `json:"brand_id,string"`
	Status      string    `json:"status"`
	Revision    int64     `json:"revision,string"`
	CreatedBy   int64     `json:"created_by,string"`
	UpdatedBy   int64     `json:"updated_by,string"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (record *Product) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (Product) TableName() string { return "products" }
