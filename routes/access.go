package routes

import (
	"go.laravel.com/auth"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"

	"app/access"
	"app/handlers/accesspages"
	"app/handlers/approvaldecisions"
	"app/handlers/approvalpolicies"
	"app/handlers/approvals"
	"app/handlers/branches"
	"app/handlers/businessactivations"
	"app/handlers/businesscontexts"
	"app/handlers/businesssettings"
	"app/handlers/guideprogress"
	"app/handlers/invitationacceptances"
	"app/handlers/invitationresends"
	"app/handlers/invitations"
	"app/handlers/locations"
	"app/handlers/memberships"
	"app/handlers/ownershiptransfers"
	"app/handlers/pendingactions"
	"app/handlers/profiles"
	"app/handlers/roles"
)

func workspaceRoutes(route *routing.Router) {
	route.Get("/invitations/{token}", invitationacceptances.Show).Name("invitations.accept")
	route.Post("/invitations/{token}/acceptance", invitationacceptances.Store).Middleware(middleware.ThrottlePerMinute(10).WithBucket("invitation-acceptance"))
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/admin/activation", businessactivations.Create)
		route.Post("/business-activations", businessactivations.Store)
		route.Get("/admin/access", businesscontexts.Show)
		route.Get("/admin/actions", pendingactions.Index)
		route.Get("/admin/profile", profiles.Show)
		route.Put("/business-context", businesscontexts.Update)
		route.Middleware(access.Workspace{}).Group(func(route *routing.Router) {
			route.Put("/businesses/{business}/profile", profiles.Update)
			route.Get("/businesses/{business}/actions", pendingactions.Show)
			route.Get("/businesses/{business}/action-summary", pendingactions.Summary)
			route.Put("/businesses/{business}/guide-progress/{guide}", guideprogress.Update)
			route.Get("/businesses/{business}/access/{section}", accesspages.Index)
			route.Get("/businesses/{business}/settings/{section}", accesspages.Index)
			route.Put("/businesses/{business}/settings", businesssettings.Update)
			route.Post("/businesses/{business}/branches", branches.Store)
			route.Put("/businesses/{business}/branches/{branch}", branches.Update)
			route.Post("/businesses/{business}/locations", locations.Store)
			route.Put("/businesses/{business}/locations/{location}", locations.Update)
			route.Post("/businesses/{business}/roles", roles.Store)
			route.Put("/businesses/{business}/roles/{role}", roles.Update)
			route.Put("/businesses/{business}/memberships/{membership}", memberships.Update)
			route.Post("/businesses/{business}/ownership-transfers", ownershiptransfers.Store)
			route.Post("/businesses/{business}/invitations", invitations.Store)
			route.Delete("/businesses/{business}/invitations/{invitation}", invitations.Destroy)
			route.Post("/businesses/{business}/invitations/{invitation}/resends", invitationresends.Store)
			route.Put("/businesses/{business}/approval-policies/{policy}", approvalpolicies.Update)
			route.Post("/businesses/{business}/approvals", approvals.Store)
			route.Post("/businesses/{business}/approvals/{approval}/decisions", approvaldecisions.Store)
		})
	})
}
