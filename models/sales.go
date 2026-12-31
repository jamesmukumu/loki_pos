package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type Sale struct {
	model.Model
	ID             int64     `json:"id,string"`
	BusinessID     int64     `json:"business_id,string"`
	BranchID       int64     `json:"branch_id,string"`
	LocationID     int64     `json:"location_id,string"`
	CustomerID     int64     `json:"customer_id,string"`
	Reference      string    `json:"reference"`
	Status         string    `json:"status"`
	Revision       int64     `json:"revision"`
	CreatedBy      int64     `json:"created_by,string"`
	TotalMinor     int64     `json:"total_minor,string"`
	FulfilledMinor int64     `json:"fulfilled_minor,string"`
	CreditMinor    int64     `json:"credit_minor,string"`
	DepositMinor   int64     `json:"deposit_minor,string"`
	PaidMinor      int64     `json:"paid_minor,string"`
	Currency       string    `json:"currency"`
	DocumentDate   string    `json:"document_date"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (*Sale) TableName() string { return "sales" }
func (r *Sale) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SaleLine struct {
	model.Model
	ID             int64           `json:"id,string"`
	BusinessID     int64           `json:"business_id,string"`
	SaleID         int64           `json:"sale_id,string"`
	VariantID      int64           `json:"variant_id,string"`
	ConversionID   int64           `json:"conversion_id,string"`
	LotID          int64           `json:"lot_id,string"`
	SerialID       int64           `json:"serial_id,string"`
	SKU            string          `json:"sku"`
	Name           string          `json:"name"`
	CategoryID     int64           `json:"category_id,string"`
	Quantity       numeric.Decimal `json:"quantity"`
	Fulfilled      numeric.Decimal `json:"fulfilled"`
	Returned       numeric.Decimal `json:"returned"`
	UnitPriceMinor int64           `json:"unit_price_minor,string"`
	DiscountMinor  int64           `json:"discount_minor,string"`
	TaxRate        numeric.Decimal `json:"tax_rate"`
	NetMinor       int64           `json:"net_minor,string"`
	TaxMinor       int64           `json:"tax_minor,string"`
	TotalMinor     int64           `json:"total_minor,string"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

func (*SaleLine) TableName() string { return "sale_lines" }
func (r *SaleLine) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SaleFulfillment struct {
	model.Model
	ID            int64           `json:"id,string"`
	BusinessID    int64           `json:"business_id,string"`
	SaleID        int64           `json:"sale_id,string"`
	SaleLineID    int64           `json:"sale_line_id,string"`
	StockLineID   int64           `json:"stock_line_id,string"`
	Quantity      numeric.Decimal `json:"quantity"`
	Returned      numeric.Decimal `json:"returned"`
	Value         numeric.Decimal `json:"-"`
	ReturnedValue numeric.Decimal `json:"-"`
	NetMinor      int64           `json:"net_minor,string"`
	TaxMinor      int64           `json:"tax_minor,string"`
	TotalMinor    int64           `json:"total_minor,string"`
	ReturnedMinor int64           `json:"returned_minor,string"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (*SaleFulfillment) TableName() string { return "sale_fulfillments" }
func (r *SaleFulfillment) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type SaleReturn struct {
	model.Model
	ID            int64           `json:"id,string"`
	BusinessID    int64           `json:"business_id,string"`
	FulfillmentID int64           `json:"fulfillment_id,string"`
	StockLineID   int64           `json:"stock_line_id,string"`
	Quantity      numeric.Decimal `json:"quantity"`
	Value         numeric.Decimal `json:"-"`
	NetMinor      int64           `json:"net_minor,string"`
	TotalMinor    int64           `json:"total_minor,string"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`
}

func (*SaleReturn) TableName() string { return "sale_returns" }
func (r *SaleReturn) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
