package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type IdentifierRegistry struct {
	model.Model
	ID          int64     `json:"id,string"`
	BusinessID  int64     `json:"business_id,string"`
	VariantID   int64     `json:"variant_id,string"`
	Namespace   string    `json:"namespace"`
	LookupKey   string    `json:"lookup_key"`
	ReferenceID int64     `json:"reference_id,string"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

func (record *IdentifierRegistry) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (IdentifierRegistry) TableName() string { return "identifier_registries" }
