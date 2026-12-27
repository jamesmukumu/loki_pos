package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type LabelTemplate struct {
	model.Model
	ID          int64           `json:"id,string"`
	BusinessID  int64           `json:"business_id,string"`
	Name        string          `json:"name"`
	Version     int64           `json:"version,string"`
	WidthMM     numeric.Decimal `json:"width_mm"`
	HeightMM    numeric.Decimal `json:"height_mm"`
	Sheet       bool            `json:"sheet"`
	MarginMM    numeric.Decimal `json:"margin_mm"`
	GapMM       numeric.Decimal `json:"gap_mm"`
	DPI         int             `json:"dpi"`
	Orientation string          `json:"orientation"`
	Fields      string          `json:"fields"`
	Status      string          `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (record *LabelTemplate) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (LabelTemplate) TableName() string { return "label_templates" }
