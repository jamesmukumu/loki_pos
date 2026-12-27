package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type CatalogueImport struct {
	model.Model
	Kind        string     `json:"kind"`
	ID          int64      `json:"id,string"`
	BusinessID  int64      `json:"business_id,string"`
	CreatedBy   int64      `json:"created_by,string"`
	Status      string     `json:"status"`
	Revision    int64      `json:"revision,string"`
	Total       int        `json:"total"`
	Posted      int        `json:"posted"`
	Rejected    int        `json:"rejected"`
	ConfirmedAt *time.Time `json:"confirmed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

func (record *CatalogueImport) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (CatalogueImport) TableName() string { return "catalogue_imports" }
