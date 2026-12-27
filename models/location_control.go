package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type LocationControl struct {
	model.Model
	ID               int64     `json:"id,string"`
	BusinessID       int64     `json:"business_id,string"`
	LocationID       int64     `json:"location_id,string"`
	FreezeDocumentID int64     `json:"freeze_document_id,string"`
	Generation       int64     `json:"generation,string"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (record *LocationControl) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (LocationControl) TableName() string { return "location_controls" }
