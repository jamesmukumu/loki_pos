package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type StockDocumentLine struct {
	model.Model
	CostReviewed          bool            `json:"-"`
	TargetBucket          string          `json:"target_bucket"`
	TaxRate               numeric.Decimal `json:"-"`
	ID                    int64           `json:"id,string"`
	BusinessID            int64           `json:"business_id,string"`
	DocumentID            int64           `json:"document_id,string"`
	VariantID             int64           `json:"variant_id,string"`
	ConversionID          int64           `json:"conversion_id,string"`
	Factor                numeric.Decimal `json:"factor"`
	Quantity              numeric.Decimal `json:"quantity"`
	Accepted              numeric.Decimal `json:"accepted"`
	Quarantined           numeric.Decimal `json:"quarantined"`
	Rejected              numeric.Decimal `json:"rejected"`
	Completed             numeric.Decimal `json:"completed"`
	Cancelled             numeric.Decimal `json:"cancelled"`
	UnitCost              numeric.Decimal `json:"-"`
	LandedCost            numeric.Decimal `json:"-"`
	ExpectedQuantity      numeric.Decimal `json:"-"`
	CountedQuantity       numeric.Decimal `json:"-"`
	SourceLineID          int64           `json:"source_line_id,string"`
	LocationID            int64           `json:"location_id,string"`
	DestinationLocationID int64           `json:"destination_location_id,string"`
	LotID                 int64           `json:"lot_id,string"`
	SerialID              int64           `json:"serial_id,string"`
	LotCode               string          `json:"lot_code"`
	SerialCode            string          `json:"serial_code"`
	ExpiresOn             string          `json:"expires_on"`
	Bucket                string          `json:"bucket"`
	Reason                string          `json:"reason"`
	SKU                   string          `json:"sku"`
	Name                  string          `json:"name"`
	CreatedAt             time.Time       `json:"created_at"`
	UpdatedAt             time.Time       `json:"updated_at"`
}

func (record *StockDocumentLine) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockDocumentLine) TableName() string { return "stock_document_lines" }
