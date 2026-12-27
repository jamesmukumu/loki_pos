package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type StockDocument struct {
	model.Model
	ID                    int64      `json:"id,string"`
	BusinessID            int64      `json:"business_id,string"`
	Kind                  string     `json:"kind"`
	Reference             string     `json:"reference"`
	Status                string     `json:"status"`
	BranchID              int64      `json:"branch_id,string"`
	DestinationBranchID   int64      `json:"destination_branch_id,string"`
	LocationID            int64      `json:"location_id,string"`
	DestinationLocationID int64      `json:"destination_location_id,string"`
	SupplierID            int64      `json:"supplier_id,string"`
	ParentID              int64      `json:"parent_id,string"`
	Revision              int64      `json:"revision,string"`
	CommercialRevision    int64      `json:"commercial_revision,string"`
	CreatedBy             int64      `json:"created_by,string"`
	UpdatedBy             int64      `json:"updated_by,string"`
	PostedBy              int64      `json:"posted_by,string"`
	Reason                string     `json:"reason"`
	Notes                 string     `json:"notes"`
	DocumentDate          string     `json:"document_date"`
	ExpectedOn            string     `json:"expected_on"`
	BusinessDate          string     `json:"business_date"`
	Timezone              string     `json:"timezone"`
	Currency              string     `json:"currency"`
	AmountMinor           int64      `json:"-"`
	ApprovalID            int64      `json:"approval_id,string"`
	ApprovalHash          string     `json:"-"`
	Generation            int64      `json:"generation,string"`
	Blind                 bool       `json:"blind"`
	Scope                 string     `json:"scope"`
	FrozenAt              *time.Time `json:"frozen_at"`
	PostedAt              *time.Time `json:"posted_at"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

func (record *StockDocument) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockDocument) TableName() string { return "stock_documents" }
