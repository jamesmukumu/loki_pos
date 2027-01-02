package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/routing"

	"app/access"
	"app/handlers/paymentconnections"
	"app/handlers/paymentmethods"
	"app/handlers/paymentsettings"
)

func paymentRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}, access.Workspace{}).Group(func(route *routing.Router) {
		base := "/businesses/{business}/payments"
		route.Get(base+"/settings", paymentsettings.Index).Name("payments.settings")
		route.Put(base+"/settings", paymentsettings.Update)
		route.Delete(base+"/settings", paymentsettings.Destroy)
		route.Post(base+"/methods", paymentmethods.Store)
		route.Put(base+"/methods/{method}", paymentmethods.Update)
		route.Delete(base+"/methods/{method}", paymentmethods.Destroy)
		route.Post(base+"/connections", paymentconnections.Store)
		route.Put(base+"/connections/{connection}", paymentconnections.Update)
		route.Delete(base+"/connections/{connection}", paymentconnections.Destroy)
	})
}
