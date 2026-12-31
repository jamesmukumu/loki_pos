package customerreceipts

import (
	"app/access"
	"app/credit"
	"app/handlers/inventoryhttp"
	"app/models"
	"app/stock"
	"go.laravel.com/web"
)

func Store(r *web.Request) *web.Response {
	return inventoryhttp.Form[credit.ReceiptInput](r, func(f credit.ReceiptInput) (stock.Result, error) {
		return credit.PostReceipt(r, models.CurrentUser(r).ID, access.From(r).Business.ID, r.Header.Get("Idempotency-Key"), f)
	})
}
func Destroy(r *web.Request) *web.Response {
	return inventoryhttp.Form[credit.ReversalInput](r, func(f credit.ReversalInput) (stock.Result, error) {
		return credit.ReverseReceipt(r, models.CurrentUser(r).ID, access.From(r).Business.ID, inventoryhttp.ID(r, "receipt"), r.Header.Get("Idempotency-Key"), f)
	})
}
