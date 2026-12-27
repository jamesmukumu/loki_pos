package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type RolePermission struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	RoleID        int64     `json:"role_id,string"`
	PermissionKey string    `json:"permission_key"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (record *RolePermission) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
