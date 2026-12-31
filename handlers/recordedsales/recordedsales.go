package recordedsales

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/sales"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[sales.Input](r, func(f sales.Input) (stock.Result, error) {
		return sales.Record(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
