package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type StockEvidence struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	DocumentID  int64     `json:"document_id,string"`
	AssetID     int64     `json:"asset_id,string"`
	Kind        string    `json:"kind"`
	RetainUntil time.Time `json:"retain_until"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (record *StockEvidence) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockEvidence) TableName() string { return "stock_evidences" }
