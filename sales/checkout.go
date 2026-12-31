package sales

import (
	"app/models"
	"app/stock"
	"context"
)

func Record(ctx context.Context, userID, businessID int64, key string, f Input) (stock.Result, error) {
	if err := stock.RequireKey(key); err != nil {
		return stock.Result{}, err
	}
	return stock.Change(ctx, userID, businessID, "sales.fulfill", f.BranchID, "sale.record", key, f, func(ctx context.Context, _ models.WorkspaceAccess) (stock.Result, error) {
		created, err := Create(ctx, userID, businessID, key, f)
		if err != nil {
			return stock.Result{}, err
		}
		reserved, err := Reserve(ctx, userID, businessID, created.DocumentID, key, Command{Revision: created.Revision})
		if err != nil {
			return stock.Result{}, err
		}
		return Fulfill(ctx, userID, businessID, created.DocumentID, key, FulfillInput{Revision: reserved.Revision})
	})
}
