package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Plan struct {
	model.Model

	ID                 int64             `json:"id"`
	Name               string            `json:"name"`
	Description        string            `json:"description"`
	Inclusions         db.JSON[[]string] `json:"inclusions"`
	Exclusions         db.JSON[[]string] `json:"exclusions"`
	IsPublished        bool              `json:"is_published"`
	PaymentPlan        string            `json:"payment_plan"`
	PlanFeeAnnually    *int              `json:"plan_fee_annually,omitzero"`
	IsDiscounted       bool              `json:"is_discounted"`
	DiscountPercentage *float64          `json:"discount_percentage,omitzero"`
	Currency           string            `json:"currency"`
	CreatedAt          time.Time         `json:"created_at"`
	UpdatedAt          time.Time         `json:"updated_at"`
	DeletedAt          *time.Time        `json:"deleted_at,omitzero"`
}
