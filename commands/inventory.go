package commands

import (
	"app/inventoryjobs"
	"app/models"
	"app/stock"
	"context"
	"encoding/json"
	"go.laravel.com/console"
	"go.laravel.com/model"
)

type InventoryWork struct{}

func (*InventoryWork) Name() string        { return "inventory:work" }
func (*InventoryWork) Description() string { return "Process a bounded inventory outbox batch" }
func (*InventoryWork) Run(ctx context.Context, c *console.Console) error {
	if err := inventoryjobs.Run(ctx); err != nil {
		return err
	}
	c.Line("Inventory work batch processed.")
	return nil
}

type InventoryReconcile struct{}

func (*InventoryReconcile) Name() string { return "inventory:reconcile" }
func (*InventoryReconcile) Description() string {
	return "Compare stock balances and valuations with the immutable ledger without repairing data"
}
func (*InventoryReconcile) Run(ctx context.Context, c *console.Console) error {
	for businesses, err := range model.Query[models.Business]().OrderBy("id").ChunkByID(ctx, 100) {
		if err != nil {
			return err
		}
		for _, business := range businesses {
			report, err := stock.Reconcile(ctx, business.ID)
			if err != nil {
				return err
			}
			data, err := json.Marshal(report)
			if err != nil {
				return err
			}
			c.Line(string(data))
		}
	}
	return nil
}
