package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type ProductMedia struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	ProductID  int64     `json:"product_id,string"`
	AssetID    int64     `json:"asset_id,string"`
	Position   int       `json:"position"`
	Primary    bool      `json:"primary"`
	Alt        string    `json:"alt"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *ProductMedia) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (ProductMedia) TableName() string { return "product_media" }
