package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type AuditEvent struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	BranchID      int64     `json:"branch_id,string"`
	ActorID       int64     `json:"actor_id,string"`
	Operation     string    `json:"operation"`
	ResourceType  string    `json:"resource_type"`
	ResourceRef   string    `json:"resource_ref"`
	Reason        string    `json:"reason"`
	Changes       string    `json:"changes"`
	CorrelationID string    `json:"correlation_id"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (record *AuditEvent) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
