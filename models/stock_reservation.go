package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type StockReservation struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	DocumentID int64     `json:"document_id,string"`
	Purpose    string    `json:"purpose"`
	Status     string    `json:"status"`
	ExpiresAt  time.Time `json:"expires_at"`
	Revision   int64     `json:"revision,string"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *StockReservation) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockReservation) TableName() string { return "stock_reservations" }
