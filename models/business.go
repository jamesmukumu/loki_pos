package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Business struct {
	model.Model
	ID                  int64     `json:"id,string"`
	SourceApplicationID int64     `json:"source_application_id,string"`
	Name                string    `json:"name"`
	Currency            string    `json:"currency"`
	Timezone            string    `json:"timezone"`
	Status              string    `json:"status"`
	EntitlementStatus   string    `json:"entitlement_status"`
	PlanID              *int64    `json:"plan_id,string"`
	AuthzRevision       int64     `json:"authz_revision,string"`
	CreatedAt           time.Time `json:"created_at"`
	UpdatedAt           time.Time `json:"updated_at"`
}

func (record *Business) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
