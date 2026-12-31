package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type SupplierInvoice struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	SupplierID   int64     `json:"supplier_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	Reference    string    `json:"reference"`
	Status       string    `json:"status"`
	Revision     int64     `json:"revision"`
	AmountMinor  int64     `json:"amount_minor,string"`
	BalanceMinor int64     `json:"balance_minor,string"`
	DueOn        string    `json:"due_on"`
	DocumentDate string    `json:"document_date"`
	Currency     string    `json:"currency"`
	Reason       string    `json:"reason"`
	CreatedBy    int64     `json:"created_by,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (*SupplierInvoice) TableName() string { return "supplier_invoices" }
func (r *SupplierInvoice) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SupplierInvoiceLine struct {
	model.Model
	ID            int64           `json:"id,string"`
	BusinessID    int64           `json:"business_id,string"`
	InvoiceID     int64           `json:"invoice_id,string"`
	ReceiptLineID int64           `json:"receipt_line_id,string"`
	Quantity      numeric.Decimal `json:"quantity"`
	AmountMinor   int64           `json:"amount_minor,string"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (*SupplierInvoiceLine) TableName() string { return "supplier_invoice_lines" }
func (r *SupplierInvoiceLine) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SupplierPayment struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	SupplierID   int64     `json:"supplier_id,string"`
	BranchID     int64     `json:"branch_id,string"`
	Reference    string    `json:"reference"`
	AmountMinor  int64     `json:"amount_minor,string"`
	DocumentDate string    `json:"document_date"`
	CreatedBy    int64     `json:"created_by,string"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (*SupplierPayment) TableName() string { return "supplier_payments" }
func (r *SupplierPayment) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SupplierAllocation struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	PaymentID   int64     `json:"payment_id,string"`
	InvoiceID   int64     `json:"invoice_id,string"`
	AmountMinor int64     `json:"amount_minor,string"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (*SupplierAllocation) TableName() string { return "supplier_allocations" }
func (r *SupplierAllocation) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type PayableEntry struct {
	model.Model
	ID           int64     `json:"id,string"`
	BusinessID   int64     `json:"business_id,string"`
	SupplierID   int64     `json:"supplier_id,string"`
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

func (*PayableEntry) TableName() string { return "payable_entries" }
func (r *PayableEntry) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SupplierCredit struct {
	model.Model
	ID             int64     `json:"id,string"`
	BusinessID     int64     `json:"business_id,string"`
	SupplierID     int64     `json:"supplier_id,string"`
	BranchID       int64     `json:"branch_id,string"`
	InvoiceID      int64     `json:"invoice_id,string"`
	ReturnID       int64     `json:"return_id,string"`
	AmountMinor    int64     `json:"amount_minor,string"`
	AvailableMinor int64     `json:"available_minor,string"`
	Reason         string    `json:"reason"`
	DocumentDate   string    `json:"document_date"`
	CreatedBy      int64     `json:"created_by,string"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (*SupplierCredit) TableName() string { return "supplier_credits" }
func (r *SupplierCredit) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SupplierCreditAllocation struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	CreditID    int64     `json:"credit_id,string"`
	InvoiceID   int64     `json:"invoice_id,string"`
	AmountMinor int64     `json:"amount_minor,string"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (*SupplierCreditAllocation) TableName() string { return "supplier_credit_allocations" }
func (r *SupplierCreditAllocation) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
