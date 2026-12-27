package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type IdempotencyRecord struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	Operation   string    `json:"operation"`
	RequestKey  string    `json:"request_key"`
	PayloadHash string    `json:"-"`
	Result      string    `json:"result"`
	ActorID     int64     `json:"actor_id,string"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (record *IdempotencyRecord) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (IdempotencyRecord) TableName() string { return "idempotency_records" }
