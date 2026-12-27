package inventorydocuments

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response  { return save(r, 0) }
func Update(r *web.Request) *web.Response { return save(r, inventoryhttp.ID(r, "document")) }
func save(r *web.Request, id int64) *web.Response {
	return inventoryhttp.Form[stock.DocumentInput](r, func(form stock.DocumentInput) (stock.Result, error) {
		return stock.SaveDocument(r, models.CurrentUser(r).ID, access.From(r).Business.ID, id, form)
	})
}
func Show(r *web.Request) *web.Response {
	result, err := stock.DocumentDetails(r, access.From(r), inventoryhttp.ID(r, "document"))
	return inventoryhttp.Reply(result, err)
}
