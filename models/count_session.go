package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type CountSession struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	AssignmentID int64     `json:"assignment_id,string"`
	MemberID     int64     `json:"member_id,string"`
	Generation   int64     `json:"generation,string"`
	Status       string    `json:"status"`
	LastSequence int64     `json:"last_sequence,string"`
	DeviceID     int64     `json:"device_id,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (record *CountSession) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (CountSession) TableName() string { return "count_sessions" }
