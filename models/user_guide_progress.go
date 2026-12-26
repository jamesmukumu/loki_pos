package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type UserGuideProgress struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	UserID     int64     `json:"user_id,string"`
	GuideKey   string    `json:"guide_key"`
	Version    int       `json:"version"`
	StepKey    string    `json:"step_key"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *UserGuideProgress) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
