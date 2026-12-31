package creditadjustments

import (
	"app/access"
	"app/credit"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[credit.AdjustmentInput](r, func(f credit.AdjustmentInput) (stock.Result, error) {
		return credit.Adjust(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
