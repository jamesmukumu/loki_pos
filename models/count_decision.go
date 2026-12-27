package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type CountDecision struct {
	model.Model
	ID             int64           `json:"id,string"`
	BusinessID     int64           `json:"business_id,string"`
	CountID        int64           `json:"count_id,string"`
	DocumentLineID int64           `json:"document_line_id,string"`
	Zone           string          `json:"zone"`
	Pass           int             `json:"pass"`
	Quantity       numeric.Decimal `json:"quantity"`
	ReviewerID     int64           `json:"reviewer_id,string"`
	Reason         string          `json:"reason"`
	Revision       int64           `json:"revision,string"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

func (record *CountDecision) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (CountDecision) TableName() string { return "count_decisions" }
