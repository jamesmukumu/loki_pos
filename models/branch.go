package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Branch struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	Code       string    `json:"code"`
	Name       string    `json:"name"`
	Timezone   string    `json:"timezone"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *Branch) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
