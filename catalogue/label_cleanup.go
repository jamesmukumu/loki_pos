package catalogue

import (
	"app/models"
	"context"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
)

func CleanupLabels(ctx context.Context) error {
	for jobs, err := range model.Query[models.LabelJob]().Where("expires_at", "<=", date.Now(ctx)).WhereIn("status", []string{"ready", "cancelled", "failed"}).ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, job := range jobs {
			if job.StorageKey != "" {
				if err := storage.Delete(ctx, job.StorageKey); err != nil {
					return err
				}
			}
			if _, err := model.Query[models.LabelJob]().WhereEq("id", job.ID).Update(ctx, db.Values{"status": "expired", "storage_key": ""}); err != nil {
				return err
			}
		}
	}
	return nil
}
