package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Membership struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	UserID        int64     `json:"user_id,string"`
	Status        string    `json:"status"`
	AuthzRevision int64     `json:"authz_revision,string"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (record *Membership) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
