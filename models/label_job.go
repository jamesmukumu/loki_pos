package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type LabelJob struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	RequestedBy int64     `json:"requested_by,string"`
	BranchID    int64     `json:"branch_id,string"`
	TemplateID  int64     `json:"template_id,string"`
	Snapshot    string    `json:"-"`
	StorageKey  string    `json:"-"`
	Status      string    `json:"status"`
	Quantity    int       `json:"quantity"`
	Error       string    `json:"error"`
	Printed     bool      `json:"printed"`
	ReprintOfID int64     `json:"reprint_of_id,string"`
	ExpiresAt   time.Time `json:"expires_at"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (record *LabelJob) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (LabelJob) TableName() string { return "label_jobs" }
