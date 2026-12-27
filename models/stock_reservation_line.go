package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type StockReservationLine struct {
	model.Model
	ID             int64           `json:"id,string"`
	BusinessID     int64           `json:"business_id,string"`
	ReservationID  int64           `json:"reservation_id,string"`
	DocumentLineID int64           `json:"document_line_id,string"`
	BalanceID      int64           `json:"balance_id,string"`
	Quantity       numeric.Decimal `json:"quantity"`
	Remaining      numeric.Decimal `json:"remaining"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

func (record *StockReservationLine) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockReservationLine) TableName() string { return "stock_reservation_lines" }
