package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"app/services"
)

type Approval struct {
	model.Model
	SourceDocumentID int64      `json:"source_document_id,string"`
	SourceHash       string     `json:"-"`
	ID               int64      `json:"id,string"`
	BusinessID       int64      `json:"business_id,string"`
	BranchID         int64      `json:"branch_id,string"`
	Operation        string     `json:"operation"`
	DocumentRef      string     `json:"document_ref"`
	DocumentRevision int64      `json:"document_revision,string"`
	AmountMinor      int64      `json:"amount_minor,string"`
	PolicyRevision   int64      `json:"policy_revision,string"`
	RequestedBy      int64      `json:"requested_by,string"`
	DecidedBy        *int64     `json:"decided_by,string"`
	Status           string     `json:"status"`
	Reason           string     `json:"reason"`
	DecidedAt        *time.Time `json:"decided_at"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
}

func (record *Approval) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
