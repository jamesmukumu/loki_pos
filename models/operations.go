package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type InventoryPeriod struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	BranchID      int64     `json:"branch_id,string"`
	ClosedThrough string    `json:"closed_through"`
	ClosedBy      int64     `json:"closed_by,string"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (*InventoryPeriod) TableName() string { return "inventory_periods" }
func (r *InventoryPeriod) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type PostingBlock struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	BranchID   int64     `json:"branch_id,string"`
	Reason     string    `json:"reason"`
	Active     bool      `json:"active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (*PostingBlock) TableName() string { return "posting_blocks" }
func (r *PostingBlock) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
