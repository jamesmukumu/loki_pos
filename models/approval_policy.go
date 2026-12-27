package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type ApprovalPolicy struct {
	model.Model
	ID             int64     `json:"id,string"`
	BusinessID     int64     `json:"business_id,string"`
	Operation      string    `json:"operation"`
	ThresholdMinor int64     `json:"threshold_minor,string"`
	Independent    bool      `json:"independent"`
	Revision       int64     `json:"revision,string"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (record *ApprovalPolicy) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
