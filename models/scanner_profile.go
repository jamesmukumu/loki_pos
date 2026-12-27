package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type ScannerProfile struct {
	model.Model
	ID              int64     `json:"id,string"`
	BusinessID      int64     `json:"business_id,string"`
	BranchID        int64     `json:"branch_id,string"`
	Name            string    `json:"name"`
	Mode            string    `json:"mode"`
	Locale          string    `json:"locale"`
	Suffix          string    `json:"suffix"`
	Prefix          string    `json:"prefix"`
	Formats         string    `json:"formats"`
	ParserID        int64     `json:"parser_id,string"`
	LabelTemplateID int64     `json:"label_template_id,string"`
	Certified       bool      `json:"certified"`
	Certification   string    `json:"certification"`
	Revision        int64     `json:"revision,string"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (record *ScannerProfile) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (ScannerProfile) TableName() string { return "scanner_profiles" }
