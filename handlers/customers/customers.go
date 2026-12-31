package customers

import (
	"app/access"
	"app/credit"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[credit.CustomerInput](r, func(f credit.CustomerInput) (stock.Result, error) {
		return credit.SaveCustomer(r, models.CurrentUser(r).ID, access.From(r).Business.ID, inventoryhttp.ID(r, "customer"), f)
	})
}
func Update(r *web.Request) *web.Response { return Store(r) }
