package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Permission struct {
	model.Model
	ID          int64     `json:"id,string"`
	Key         string    `json:"key"`
	Module      string    `json:"module"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (record *Permission) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
