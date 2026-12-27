package inventoryhttp

import (
	"app/inventoryjobs"
	"app/stock"
	"context"
	"errors"
	"go.laravel.com/db"
	"go.laravel.com/queue"
	"go.laravel.com/web"
	"log/slog"
	"strconv"
)

func ID(r *web.Request, key string) int64 {
	id, _ := strconv.ParseInt(r.PathValue(key), 10, 64)
	return id
}
func Reply(value any, err error) *web.Response {
	if err != nil {
		var problem *stock.Error
		if errors.As(err, &problem) {
			return web.JSON(problem).WithStatus(problem.Status)
		}
		if db.IsNotFound(err) {
			return web.Abort(404)
		}
		return web.Fail(err)
	}
	return web.JSON(value).WithHeader("Cache-Control", "no-store")
}
func Form[T any](r *web.Request, action func(T) (stock.Result, error)) *web.Response {
	form, err := r.Validate[T]()
	if err != nil {
		return web.Fail(err)
	}
	value, err := action(form)
	if err == nil {
		Wake(r)
	}
	return Reply(value, err)
}
func Wake(ctx context.Context) {
	if _, err := queue.Dispatch(ctx, inventoryjobs.Work{}); err != nil {
		slog.WarnContext(ctx, "Inventory queue wake-up failed; durable outbox will retry through scheduler", "error", err)
	}
}
