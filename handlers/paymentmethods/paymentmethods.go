package paymentmethods

import (
	"strconv"

	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[access.PaymentMethodInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.CreatePaymentMethod(r, models.CurrentUser(r).ID, access.From(r).Business.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Payment method added.")
}

func Update(r *web.Request) *web.Response {
	ref, err := strconv.ParseInt(r.PathValue("method"), 10, 64)
	if err != nil || ref <= 0 {
		return web.Abort(404)
	}
	form, err := r.Validate[access.PaymentMethodInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.UpdatePaymentMethod(r, models.CurrentUser(r).ID, access.From(r).Business.ID, ref, form); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Payment method saved.")
}

func Destroy(r *web.Request) *web.Response {
	ref, err := strconv.ParseInt(r.PathValue("method"), 10, 64)
	if err != nil || ref <= 0 {
		return web.Abort(404)
	}
	if err := access.DeletePaymentMethod(r, models.CurrentUser(r).ID, access.From(r).Business.ID, ref); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Payment method deleted.")
}
