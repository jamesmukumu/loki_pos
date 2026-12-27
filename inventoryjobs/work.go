package inventoryjobs

import (
	"context"
	"errors"
	"fmt"
	"time"

	"app/catalogue"
	"app/models"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

type Work struct{}

func (Work) Handle(ctx context.Context) error { return Run(ctx) }

func Run(ctx context.Context) error {
	candidates, err := model.Query[models.InventoryOutbox]().WhereIn("status", []string{"pending", "processing"}).Where("next_attempt_at", "<=", date.Now(ctx)).OrderBy("next_attempt_at").OrderBy("id").Limit(20).Get(ctx)
	if err != nil {
		return err
	}
	claimed := []models.InventoryOutbox{}
	for _, candidate := range candidates {
		var event models.InventoryOutbox
		err := db.Transaction(ctx, func(ctx context.Context) error {
			item, err := model.Query[models.InventoryOutbox]().WhereEq("id", candidate.ID).LockForUpdate().First(ctx)
			if err != nil {
				return err
			}
			if item.Status != "pending" && item.Status != "processing" || item.NextAttemptAt.After(date.Now(ctx)) {
				return nil
			}
			earlier, err := model.Query[models.InventoryOutbox]().WhereEq("business_id", item.BusinessID).WhereEq("aggregate_id", item.AggregateID).Where("aggregate_revision", "<", item.AggregateRevision).Where("status", "!=", "done").Count(ctx)
			if err != nil {
				return err
			}
			if earlier > 0 {
				return nil
			}
			item.Status = "processing"
			item.NextAttemptAt = date.Now(ctx).Add(5 * time.Minute)
			if err := model.Save(ctx, &item); err != nil {
				return err
			}
			event = item
			return nil
		})
		if err != nil {
			return err
		}
		if event.ID != 0 {
			claimed = append(claimed, event)
		}
	}
	queue := make(chan models.InventoryOutbox, len(claimed))
	results := make(chan error, len(claimed))
	for _, item := range claimed {
		queue <- item
	}
	close(queue)
	for range min(2, len(claimed)) {
		go func() {
			for event := range queue {
				results <- process(ctx, event)
			}
		}()
	}
	var failures []error
	for range claimed {
		if err := <-results; err != nil {
			failures = append(failures, err)
		}
	}
	failures = append(failures, catalogue.CleanupMedia(ctx), catalogue.CleanupLabels(ctx))
	return errors.Join(failures...)
}

func process(ctx context.Context, event models.InventoryOutbox) error {
	var workErr error
	switch event.EventType {
	case "media.process":
		workErr = catalogue.ProcessMedia(ctx, event.BusinessID, event.AggregateID)
	case "labels.render":
		workErr = catalogue.ProcessLabelJob(ctx, event.BusinessID, event.AggregateID)
	case "catalogue.import":
		workErr = catalogue.ProcessImport(ctx, event.BusinessID, event.AggregateID)
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		item, err := model.Query[models.InventoryOutbox]().WhereEq("id", event.ID).LockForUpdate().First(ctx)
		if err != nil {
			return err
		}
		if item.Status == "done" {
			return nil
		}
		if workErr != nil {
			item.Attempts++
			item.LastError = "Processing failed. Review the source job and retry after correcting its configuration or permissions."
			item.Status = "pending"
			if item.Attempts >= 5 {
				item.Status = "failed"
			}
			item.NextAttemptAt = date.Now(ctx).Add(time.Duration(min(300, 1<<min(item.Attempts, 8))) * time.Second)
			if err := model.Save(ctx, &item); err != nil {
				return err
			}
			return nil
		}
		if _, _, err := model.FirstOrCreate[models.ConsumedEvent](ctx, db.Values{"business_id": item.BusinessID, "event_id": item.ID, "consumer": "inventory.worker.v1"}, db.Values{}); err != nil {
			return err
		}
		item.Status = "done"
		item.LastError = ""
		return model.Save(ctx, &item)
	})
}

func Retry(ctx context.Context, businessID, id int64) error {
	item, err := model.Query[models.InventoryOutbox]().WhereEq("business_id", businessID).WhereEq("id", id).First(ctx)
	if err != nil {
		return err
	}
	if item.Status != "failed" && item.Status != "pending" {
		return fmt.Errorf("only failed or waiting events can be retried")
	}
	_, err = model.Query[models.InventoryOutbox]().WhereEq("business_id", businessID).WhereEq("id", id).Update(ctx, db.Values{"status": "pending", "attempts": 0, "last_error": "", "next_attempt_at": date.Now(ctx)})
	return err
}
