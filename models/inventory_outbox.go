package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type InventoryOutbox struct {
	model.Model
	ID                int64     `json:"id,string"`
	BusinessID        int64     `json:"business_id,string"`
	AggregateID       int64     `json:"aggregate_id,string"`
	AggregateRevision int64     `json:"aggregate_revision,string"`
	EventType         string    `json:"event_type"`
	Version           int       `json:"version"`
	Payload           string    `json:"-"`
	Status            string    `json:"status"`
	Attempts          int       `json:"attempts"`
	NextAttemptAt     time.Time `json:"next_attempt_at"`
	LastError         string    `json:"last_error"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

func (record *InventoryOutbox) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (InventoryOutbox) TableName() string { return "inventory_outboxes" }
