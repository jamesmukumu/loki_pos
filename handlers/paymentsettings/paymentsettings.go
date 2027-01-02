package paymentsettings

import (
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/access"
	"app/models"
)

func Index(r *web.Request) *web.Response {
	actor := access.From(r)
	if !actor.Can("payments.settings.manage", 0) {
		return web.Abort(403)
	}
	settings, err := model.Query[models.PaymentSettings]().WhereEq("business_id", actor.Business.ID).First(r)
	var preferences *models.PaymentSettings
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}
	if err == nil {
		preferences = &settings
	}
	methods, err := model.Query[models.PaymentMethod]().WhereEq("business_id", actor.Business.ID).OrderBy("display_order").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	connections, err := model.Query[models.PaymentConnection]().WhereEq("business_id", actor.Business.ID).OrderBy("provider").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	businesses, err := access.Workspaces(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	r.Session().Put("business_id", strconv.FormatInt(actor.Business.ID, 10))
	return inertia.Render("Admin/PaymentSettings", inertia.Props{
		"workspace": actor.Visible(), "businesses": businesses, "active_branch_id": access.SelectedBranch(r, actor),
		"settings": preferences, "methods": methods, "connections": connections,
	})
}

func Update(r *web.Request) *web.Response {
	form, err := r.Validate[access.PaymentSettingsInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.SavePaymentSettings(r, models.CurrentUser(r).ID, access.From(r).Business.ID, form); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Payment preferences saved.")
}

func Destroy(r *web.Request) *web.Response {
	if err := access.DeletePaymentSettings(r, models.CurrentUser(r).ID, access.From(r).Business.ID); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "Payment preferences reset.")
}
