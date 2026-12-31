package commands

import (
	"app/inventoryjobs"
	"app/operations"
	"context"
	"encoding/json"
	"fmt"
	laravel "go.laravel.com"
	"go.laravel.com/console"
	"strconv"
)

type CommercialReconcile struct{}

func (*CommercialReconcile) Name() string { return "commercial:reconcile" }
func (*CommercialReconcile) Description() string {
	return "Compare inventory and financial projections with their ledgers"
}
func (*CommercialReconcile) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "BUSINESS_ID", Required: true}}
}
func (*CommercialReconcile) Run(ctx context.Context, c *console.Console) error {
	id, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("a positive business ID is required")
	}
	report, err := operations.Reconcile(ctx, id)
	if err != nil {
		return err
	}
	data, err := json.Marshal(report)
	if err != nil {
		return err
	}
	c.Line(string(data))
	if len(report.Mismatches) > 0 {
		return fmt.Errorf("ledger reconciliation failed")
	}
	return nil
}

type InventoryRebuild struct{}

func (*InventoryRebuild) Name() string { return "inventory:rebuild" }
func (*InventoryRebuild) Description() string {
	return "Block posting and rebuild inventory, financial and report projections from ledgers"
}
func (*InventoryRebuild) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "BUSINESS_ID", Required: true}}
}
func (*InventoryRebuild) Run(ctx context.Context, c *console.Console) error {
	id, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil || id <= 0 {
		return fmt.Errorf("a positive business ID is required")
	}
	if err := operations.Rebuild(ctx, id); err != nil {
		return err
	}
	c.Line("Rebuild reconciled. Posting resumed.")
	return nil
}

type InventoryRetry struct{}

func (*InventoryRetry) Name() string { return "inventory:retry" }
func (*InventoryRetry) Description() string {
	return "Retry a failed outbox event after its cause is resolved"
}
func (*InventoryRetry) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "BUSINESS_ID", Required: true}, {Name: "EVENT_ID", Required: true}}
}
func (*InventoryRetry) Run(ctx context.Context, c *console.Console) error {
	business, err := strconv.ParseInt(c.Args[0], 10, 64)
	if err != nil {
		return err
	}
	id, err := strconv.ParseInt(c.Args[1], 10, 64)
	if err != nil {
		return err
	}
	return inventoryjobs.Retry(ctx, business, id)
}
