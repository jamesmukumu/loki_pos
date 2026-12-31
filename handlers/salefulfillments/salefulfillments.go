package salefulfillments

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/sales"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[sales.FulfillInput](r, func(f sales.FulfillInput) (stock.Result, error) {
		return sales.Fulfill(r, models.CurrentUser(r).ID, access.From(r).Business.ID, inventoryhttp.ID(r, "sale"), r.Header.Get("Idempotency-Key"), f)
	})
}
