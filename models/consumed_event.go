package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type ConsumedEvent struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	EventID    int64     `json:"event_id,string"`
	Consumer   string    `json:"consumer"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *ConsumedEvent) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (ConsumedEvent) TableName() string { return "consumed_events" }
