package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
	"time"
)

type ReportJob struct {
	model.Model
	ID            int64     `json:"id,string"`
	BusinessID    int64     `json:"business_id,string"`
	BranchID      int64     `json:"branch_id,string"`
	RequestedBy   int64     `json:"requested_by,string"`
	Kind          string    `json:"kind"`
	Filters       string    `json:"filters"`
	Status        string    `json:"status"`
	CostVisible   bool      `json:"-"`
	MarginVisible bool      `json:"-"`
	Path          string    `json:"path"`
	Error         string    `json:"error"`
	DataThrough   time.Time `json:"data_through"`
	ExpiresAt     time.Time `json:"expires_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (*ReportJob) TableName() string { return "report_jobs" }
func (r *ReportJob) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type DailyFact struct {
	model.Model
	ID              int64           `json:"id,string"`
	BusinessID      int64           `json:"business_id,string"`
	BranchID        int64           `json:"branch_id,string"`
	VariantID       int64           `json:"variant_id,string"`
	BusinessDate    string          `json:"business_date"`
	NetUnits        numeric.Decimal `json:"net_units"`
	NetRevenueMinor int64           `json:"net_revenue_minor,string"`
	COGS            numeric.Decimal `json:"cogs"`
	OwnedValue      numeric.Decimal `json:"owned_value"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (*DailyFact) TableName() string { return "daily_facts" }
func (r *DailyFact) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

type ReplenishmentAlert struct {
	model.Model
	ID         int64           `json:"id,string"`
	BusinessID int64           `json:"business_id,string"`
	BranchID   int64           `json:"branch_id,string"`
	VariantID  int64           `json:"variant_id,string"`
	Condition  string          `json:"condition"`
	Status     string          `json:"status"`
	Quantity   numeric.Decimal `json:"quantity"`
	CreatedAt  time.Time       `json:"created_at"`
	UpdatedAt  time.Time       `json:"updated_at"`
}

func (*ReplenishmentAlert) TableName() string { return "replenishment_alerts" }
func (r *ReplenishmentAlert) Creating(ctx context.Context) error {
	if r.ID == 0 {
		r.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}
