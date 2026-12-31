package replenishments

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/reports"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[reports.ReplenishInput](r, func(f reports.ReplenishInput) (stock.Result, error) {
		return reports.Propose(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
