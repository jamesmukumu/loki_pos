package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type StockJournal struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	DocumentID    int64     `json:"document_id,string"`
	Action        string    `json:"action"`
	Sequence      int64     `json:"sequence,string"`
	PostedBy      int64     `json:"posted_by,string"`
	CorrelationID string    `json:"correlation_id"`
	ReversalOfID  int64     `json:"reversal_of_id,string"`
	BusinessDate  string    `json:"business_date"`
	Timezone      string    `json:"timezone"`
	Reason        string    `json:"reason"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (record *StockJournal) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (StockJournal) TableName() string { return "stock_journals" }
