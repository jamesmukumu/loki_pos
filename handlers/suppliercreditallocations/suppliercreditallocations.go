package suppliercreditallocations

import (
	"app/access"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"app/supplierfinance"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[supplierfinance.CreditAllocationInput](r, func(f supplierfinance.CreditAllocationInput) (stock.Result, error) {
		return supplierfinance.AllocateCredit(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
