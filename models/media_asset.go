package models

import (
	"app/services"
	"context"
	"go.laravel.com/model"
	"time"
)

type MediaAsset struct {
	model.Model
	DocumentID int64      `json:"document_id,string"`
	ID         int64      `json:"id,string"`
	BusinessID int64      `json:"business_id,string"`
	UploaderID int64      `json:"uploader_id,string"`
	StorageKey string     `json:"-"`
	MIME       string     `json:"mime"`
	Size       int64      `json:"size,string"`
	Width      int        `json:"width"`
	Height     int        `json:"height"`
	Checksum   string     `json:"-"`
	Status     string     `json:"status"`
	Error      string     `json:"error"`
	ExpiresAt  time.Time  `json:"expires_at"`
	DeletedAt  *time.Time `json:"deleted_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

func (record *MediaAsset) Creating(ctx context.Context) error {
	if record.ID == 0 {
		record.ID = services.From(ctx).Snowflake.Generate().Int64()
	}
	return nil
}

func (MediaAsset) TableName() string { return "media_assets" }
