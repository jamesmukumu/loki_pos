package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type InvitationGrant struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	InvitationID int64     `json:"invitation_id,string"`
	RoleID       int64     `json:"role_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (record *InvitationGrant) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
