package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type CountObservation struct {
	model.Model
	AcknowledgedTotal numeric.Decimal `json:"acknowledged_total"`
	DocumentLineID    int64           `json:"document_line_id,string"`
	ID                int64           `json:"id,string"`
	BusinessID        int64           `json:"business_id,string"`
	SessionID         int64           `json:"session_id,string"`
	ClientEventID     string          `json:"client_event_id"`
	Sequence          int64           `json:"sequence,string"`
	PayloadHash       string          `json:"-"`
	VariantID         int64           `json:"variant_id,string"`
	LotID             int64           `json:"lot_id,string"`
	SerialID          int64           `json:"serial_id,string"`
	ConversionID      int64           `json:"conversion_id,string"`
	Quantity          numeric.Decimal `json:"quantity"`
	BaseQuantity      numeric.Decimal `json:"base_quantity"`
	Mode              string          `json:"mode"`
	InputMethod       string          `json:"input_method"`
	RawCode           string          `json:"raw_code"`
	ReversalOfID      int64           `json:"reversal_of_id,string"`
	Generation        int64           `json:"generation,string"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`
}

func (record *CountObservation) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (CountObservation) TableName() string { return "count_observations" }
