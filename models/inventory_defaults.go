package models

import (
	"app/services"
	"context"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"
)

func EnsureInventoryDefaults(ctx context.Context, businessID int64) error {
	for _, code := range []string{"each", "kg", "g", "l", "ml", "m"} {
		dimension, precision := "count", 0
		switch code {
		case "kg", "g":
			dimension = "mass"
			precision = 6
		case "l", "ml":
			dimension = "volume"
			precision = 6
		case "m":
			dimension = "length"
			precision = 6
		}
		if _, _, err := model.FirstOrCreate[InventoryUnit](ctx, db.Values{"business_id": businessID, "code": code}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64(), "name": code, "dimension": dimension, "precision": precision}); err != nil {
			return err
		}
	}
	for _, operation := range []string{"purchasing.approve", "adjustments.approve", "transfers.approve", "transfers.resolve_loss", "supplier_returns.approve", "counts.reconcile", "inventory.opening.approve"} {
		if _, _, err := model.FirstOrCreate[ApprovalPolicy](ctx, db.Values{"business_id": businessID, "operation": operation}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64(), "threshold_minor": 0, "independent": true, "revision": 1}); err != nil {
			return err
		}
	}
	for _, t := range []struct {
		Name          string
		Width, Height string
		Sheet         bool
	}{{"Thermal 40 × 30 mm", "40", "30", false}, {"Thermal 50 × 30 mm", "50", "30", false}, {"A4 sheet · 50 × 30 mm", "50", "30", true}} {
		if _, _, err := model.FirstOrCreate[LabelTemplate](ctx, db.Values{"business_id": businessID, "name": t.Name, "version": 1}, db.Values{"id": services.From(ctx).Snowflake.Generate().Int64(), "width_mm": numeric.MustParse(t.Width), "height_mm": numeric.MustParse(t.Height), "sheet": t.Sheet, "margin_mm": numeric.FromInt(2), "gap_mm": numeric.FromInt(2), "dpi": 300, "orientation": "P", "fields": "name,sku,barcode,unit,lot,expiry", "status": "active"}); err != nil {
			return err
		}
	}
	return nil
}
