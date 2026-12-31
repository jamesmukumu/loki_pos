package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type Customer struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	BranchID   int64     `json:"branch_id,string"`
	Name       string    `json:"name"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
	Status     string    `json:"status"`
	Revision   int64     `json:"revision"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (*Customer) TableName() string { return "customers" }
func (r *Customer) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type CreditAccount struct {
	model.Model
	ID               int64     `json:"id,string"`
	BusinessID       int64     `json:"business_id,string"`
	CustomerID       int64     `json:"customer_id,string"`
	LimitMinor       int64     `json:"limit_minor,string"`
	BalanceMinor     int64     `json:"balance_minor,string"`
	DepositMinor     int64     `json:"deposit_minor,string"`
	HeldDepositMinor int64     `json:"held_deposit_minor,string"`
	HeldMinor        int64     `json:"held_minor,string"`
	TermsDays        int64     `json:"terms_days"`
	Status           string    `json:"status"`
	Revision         int64     `json:"revision"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

func (*CreditAccount) TableName() string { return "credit_accounts" }
func (r *CreditAccount) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type CreditHold struct {
	model.Model
	ID                    int64     `json:"id,string"`
	BusinessID            int64     `json:"business_id,string"`
	ApprovalID            int64     `json:"approval_id,string"`
	CommercialRevision    int64     `json:"commercial_revision"`
	CustomerID            int64     `json:"customer_id,string"`
	SaleID                int64     `json:"sale_id,string"`
	AmountMinor           int64     `json:"amount_minor,string"`
	DepositMinor          int64     `json:"deposit_minor,string"`
	RemainingDepositMinor int64     `json:"remaining_deposit_minor,string"`
	RemainingMinor        int64     `json:"remaining_minor,string"`
	Status                string    `json:"status"`
	ExpiresAt             time.Time `json:"expires_at"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

func (*CreditHold) TableName() string { return "credit_holds" }
func (r *CreditHold) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type CustomerInvoice struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	CustomerID   int64     `json:"customer_id,string"`
	SaleID       int64     `json:"sale_id,string"`
	DocumentID   int64     `json:"document_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	Status       string    `json:"status"`
	TotalMinor   int64     `json:"total_minor,string"`
	BalanceMinor int64     `json:"balance_minor,string"`
	DueOn        string    `json:"due_on"`
	DocumentDate string    `json:"document_date"`
	Currency     string    `json:"currency"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (*CustomerInvoice) TableName() string { return "customer_invoices" }
func (r *CustomerInvoice) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type CustomerReceipt struct {
	model.Model
	ID             int64     `json:"id,string"`
	BusinessID     int64     `json:"business_id,string"`
	CustomerID     int64     `json:"customer_id,string"`
	BranchID       int64     `json:"branch_id,string"`
	AmountMinor    int64     `json:"amount_minor,string"`
	AllocatedMinor int64     `json:"allocated_minor,string"`
	Reference      string    `json:"reference"`
	Status         string    `json:"status"`
	ReversalOfID   int64     `json:"reversal_of_id,string"`
	DocumentDate   string    `json:"document_date"`
	CreatedBy      int64     `json:"created_by,string"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (*CustomerReceipt) TableName() string { return "customer_receipts" }
func (r *CustomerReceipt) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type ReceiptAllocation struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	ReceiptID   int64     `json:"receipt_id,string"`
	InvoiceID   int64     `json:"invoice_id,string"`
	AmountMinor int64     `json:"amount_minor,string"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (*ReceiptAllocation) TableName() string { return "receipt_allocations" }
func (r *ReceiptAllocation) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type ReceivableEntry struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	CustomerID   int64     `json:"customer_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	InvoiceID    int64     `json:"invoice_id,string"`
	SourceType   string    `json:"source_type"`
	SourceID     int64     `json:"source_id,string"`
	AmountMinor  int64     `json:"amount_minor,string"`
	DocumentDate string    `json:"document_date"`
	CreatedBy    int64     `json:"created_by,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (*ReceivableEntry) TableName() string { return "receivable_entries" }
func (r *ReceivableEntry) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type CustomerDepositEntry struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	CustomerID   int64     `json:"customer_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	SourceType   string    `json:"source_type"`
	SourceID     int64     `json:"source_id,string"`
	AmountMinor  int64     `json:"amount_minor,string"`
	DocumentDate string    `json:"document_date"`
	CreatedBy    int64     `json:"created_by,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (*CustomerDepositEntry) TableName() string { return "customer_deposit_entries" }
func (r *CustomerDepositEntry) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type CreditAdjustment struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	CustomerID   int64     `json:"customer_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	InvoiceID    int64     `json:"invoice_id,string"`
	SaleID       int64     `json:"sale_id,string"`
	Kind         string    `json:"kind"`
	AmountMinor  int64     `json:"amount_minor,string"`
	Reason       string    `json:"reason"`
	Status       string    `json:"status"`
	ApprovalID   int64     `json:"approval_id,string"`
	Revision     int64     `json:"revision"`
	CreatedBy    int64     `json:"created_by,string"`
	DocumentDate string    `json:"document_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (*CreditAdjustment) TableName() string { return "credit_adjustments" }
func (r *CreditAdjustment) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
