package inventoryperiods

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/operations"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[operations.PeriodInput](r, func(f operations.PeriodInput) (stock.Result, error) {
		return operations.ClosePeriod(r, models.CurrentUser(r).ID, access.From(r).Business.ID, f)
	})
}
