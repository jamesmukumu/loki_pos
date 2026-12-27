package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type StockBalance struct {
	model.Model
	ID          int64           `json:"id,string"`
	BusinessID  int64           `json:"business_id,string"`
	VariantID   int64           `json:"variant_id,string"`
	BranchID    int64           `json:"branch_id,string"`
	LocationID  int64           `json:"location_id,string"`
	TransitID   int64           `json:"transit_id,string"`
	TrackingKey string          `json:"tracking_key"`
	LotID       int64           `json:"lot_id,string"`
	SerialID    int64           `json:"serial_id,string"`
	Bucket      string          `json:"bucket"`
	Quantity    numeric.Decimal `json:"quantity"`
	Reserved    numeric.Decimal `json:"reserved"`
	Value       numeric.Decimal `json:"-"`
	Revision    int64           `json:"revision,string"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func (record *StockBalance) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockBalance) TableName() string { return "stock_balances" }
