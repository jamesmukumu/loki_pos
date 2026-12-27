package routes

import (
	"app/access"
	"app/handlers/inventoryassets"
	"app/handlers/inventorycatalogue"
	"app/handlers/inventorydocuments"
	"app/handlers/inventoryexports"
	"app/handlers/inventoryoperations"
	"go.laravel.com/auth"
	"go.laravel.com/routing"
)

func inventoryRoutes(route *routing.Router) {
	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Middleware(access.Workspace{}).Group(func(route *routing.Router) {
			base := "/businesses/{business}/inventory"
			route.Get(base+"/exports/{resource}", inventoryexports.Show)
			route.Post(base+"/catalogue/{resource}", inventorycatalogue.Store)
			route.Put(base+"/catalogue/{resource}/{record}", inventorycatalogue.Update)
			route.Post(base+"/scans", inventorycatalogue.Show)
			route.Post(base+"/assets/{resource}/{record}", inventoryassets.Store)
			route.Put(base+"/assets/media/{record}", inventoryassets.Update)
			route.Get(base+"/assets/{resource}/{record}", inventoryassets.Show)
			route.Post(base+"/documents", inventorydocuments.Store)
			route.Put(base+"/documents/{document}", inventorydocuments.Update)
			route.Get(base+"/documents/{document}", inventorydocuments.Show)
			route.Post(base+"/documents/{document}/{operation}", inventoryoperations.Store)
		})
	})
}
