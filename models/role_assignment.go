package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type RoleAssignment struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	MembershipID int64     `json:"membership_id,string"`
	RoleID       int64     `json:"role_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (record *RoleAssignment) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
