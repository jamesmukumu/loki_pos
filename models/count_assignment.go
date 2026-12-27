package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type CountAssignment struct {
	model.Model
	ID         int64     `json:"id,string"`
	BusinessID int64     `json:"business_id,string"`
	CountID    int64     `json:"count_id,string"`
	Zone       string    `json:"zone"`
	Pass       int       `json:"pass"`
	AssigneeID int64     `json:"assignee_id,string"`
	Status     string    `json:"status"`
	Revision   int64     `json:"revision,string"`
	Generation int64     `json:"generation,string"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

func (record *CountAssignment) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (CountAssignment) TableName() string { return "count_assignments" }
