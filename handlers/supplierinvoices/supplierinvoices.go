package supplierinvoices

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"app/supplierfinance"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[supplierfinance.InvoiceInput](r, func(f supplierfinance.InvoiceInput) (stock.Result, error) {
		return supplierfinance.CreateInvoice(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
