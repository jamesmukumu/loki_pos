package models

import (
	"time"

	"go.laravel.com/model"
)

type Application struct {
	model.Model

	ID                           int64     `json:"id"`
	InstitutionName              string    `json:"institution_name"`
	InstitutionEmail             string    `json:"institution_email"`
	InstitutionPrimaryPhone      string    `json:"institution_primary_phone"`
	InstitutionSecondaryPhone    *string   `json:"institution_secondary_phone"`
	InstitutionNumberOfEmployees int16     `json:"institution_number_of_employees" db:",default"`
	BusinessType                 string    `json:"business_type" db:",default"`
	PlanID                       *int64    `json:"plans_id" db:"plans_id"`
	UserID                       int64     `json:"users_id" db:"users_id"`
	IsApplicationComplete        bool      `json:"is_application_complete" db:",default"`
	HasRequestedDemo             bool      `json:"has_requested_demo" db:",default"`
	CreatedAt                    time.Time `json:"created_at"`
	UpdatedAt                    time.Time `json:"updated_at"`
	CommonPaymentOptionUsed      string    `json:"common_payment_option_used" db:",default"`
	ApplicationRef               int64     `json:"application_ref,string"`
	CompletedStep                int       `json:"completed_step" db:",default"`
	Revision                     int       `json:"revision" db:",default"`

	Plan *Plan `json:"plan,omitzero" model:"belongs_to,foreign_key=plans_id"`
	User *User `json:"user,omitzero" model:"belongs_to,foreign_key=users_id"`
}
