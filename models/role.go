package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Role struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	Key        string    `json:"key"`
	Name       string    `json:"name"`
	IsOwner    bool      `json:"is_owner"`
	Revision   int64     `json:"revision,string"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *Role) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
