package models

import (
	"time"

	"go.laravel.com/model"
)

type Session struct {
	model.Model

	ID           string    `json:"id"`
	UserID       *int64    `json:"user_id,omitzero"`
	IPAddress    *string   `json:"ip_address,omitzero"`
	UserAgent    *string   `json:"user_agent,omitzero"`
	Payload      string    `json:"payload"`
	LastActivity time.Time `json:"last_activity"`
}
