package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type CatalogueImportRow struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	ImportID   int64     `json:"import_id,string"`
	RowNumber  int       `json:"row_number"`
	Payload    string    `json:"payload"`
	Status     string    `json:"status"`
	Error      string    `json:"error"`
	VariantID  int64     `json:"variant_id,string"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *CatalogueImportRow) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (CatalogueImportRow) TableName() string { return "catalogue_import_rows" }
