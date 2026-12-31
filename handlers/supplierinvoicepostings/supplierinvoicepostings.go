package supplierinvoicepostings

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"app/supplierfinance"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[supplierfinance.PostingInput](r, func(f supplierfinance.PostingInput) (stock.Result, error) {
		return supplierfinance.PostInvoice(r, models.CurrentUser(r).ID, access.From(r).Business.ID, inventoryhttp.ID(r, "invoice"), r.Header.Get("Idempotency-Key"), f)
	})
}
