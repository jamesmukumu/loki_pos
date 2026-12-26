package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Invitation struct {
	model.Model
	ID             int64      `json:"id,string"`
	BusinessID     int64      `json:"business_id,string"`
	Email          string     `json:"email"`
	TokenDigest    string     `json:"-"`
	Status         string     `json:"status"`
	InvitedBy      int64      `json:"invited_by,string"`
	ExpiresAt      time.Time  `json:"expires_at"`
	AcceptedAt     *time.Time `json:"accepted_at"`
	DeliveryStatus string     `json:"delivery_status"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

func (record *Invitation) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
