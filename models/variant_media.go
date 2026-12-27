package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type VariantMedia struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	VariantID  int64     `json:"variant_id,string"`
	AssetID    int64     `json:"asset_id,string"`
	Position   int       `json:"position"`
	Primary    bool      `json:"primary"`
	Alt        string    `json:"alt"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *VariantMedia) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (VariantMedia) TableName() string { return "variant_media" }
