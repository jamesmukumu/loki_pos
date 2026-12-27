package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type Supplier struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	Name       string    `json:"name"`
	Code       string    `json:"code"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
	Address    string    `json:"address"`
	TermsDays  int       `json:"terms_days"`
	Status     string    `json:"status"`
	Revision   int64     `json:"revision,string"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *Supplier) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (Supplier) TableName() string { return "suppliers" }
