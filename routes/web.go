package routes

import (
	"net/http"

	workflow "app/applications"
	"app/handlers/adminpreview"
	"app/handlers/applicationcompletions"
	"app/handlers/applications"
	"app/handlers/applicationsteps"
	"app/handlers/applicationsubmissions"
	"app/handlers/commercialpages"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/passwordresetlinks"
	"app/handlers/passwords"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	workspaceRoutes(route)
	inventoryRoutes(route)
	commercialRoutes(route)
	paymentRoutes(route)
	route.Get("/", welcome.Show).Name("home").Middleware(workflow.RedirectIncomplete{})
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/admin/inventory/reports", commercialpages.Index).Name("admin.inventory.reports")
		route.Get("/admin", adminpreview.Show).Name("admin.overview")
		for _, screen := range []string{"products", "stock", "purchasing", "transfers", "stocktaking", "adjustments", "tracking"} {
			route.Get("/admin/inventory/"+screen, adminpreview.Show).Name("admin.inventory." + screen)
		}
		route.Get("/applications", applications.Show).Name("applications.show")
		route.Get("/applications/complete", applicationcompletions.Show).Name("applications.complete")
		route.Put("/applications/steps/{step}", applicationsteps.Update).Name("applications.steps.update")
		route.Post("/applications/submissions", applicationsubmissions.Store).Name("applications.submissions.store")
	})
	route.Get("/register", registrations.Create).Name("register")
	route.Post("/register", registrations.Store).Name("register.store")
	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store).Name("login.store")
		route.Get("/forgot-password", passwordresetlinks.Create).Name("password.request")
		route.Post("/forgot-password", passwordresetlinks.Store).Name("password.email").Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-links"))
		route.Get("/reset-password/{token}", passwords.Edit).Name("password.reset")
		route.Post("/reset-password", passwords.Update).Name("password.update").Middleware(middleware.ThrottlePerMinute(5).WithBucket("password-resets"))
	})
	route.Post("/logout", sessions.Destroy).Name("logout").Middleware(auth.Authenticate{})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
