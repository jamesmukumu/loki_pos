package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type StockAllocation struct {
	model.Model
	ID             int64           `json:"id,string"`
	BusinessID     int64           `json:"business_id,string"`
	DocumentLineID int64           `json:"document_line_id,string"`
	SourceLineID   int64           `json:"source_line_id,string"`
	BalanceID      int64           `json:"balance_id,string"`
	Quantity       numeric.Decimal `json:"quantity"`
	Received       numeric.Decimal `json:"received"`
	Lost           numeric.Decimal `json:"lost"`
	Value          numeric.Decimal `json:"-"`
	ReceivedValue  numeric.Decimal `json:"-"`
	LostValue      numeric.Decimal `json:"-"`
	LotID          int64           `json:"lot_id,string"`
	SerialID       int64           `json:"serial_id,string"`
	TrackingKey    string          `json:"tracking_key"`
	ReceiptLineID  int64           `json:"receipt_line_id,string"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

func (record *StockAllocation) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockAllocation) TableName() string { return "stock_allocations" }
