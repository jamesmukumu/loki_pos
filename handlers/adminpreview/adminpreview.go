package adminpreview

import (
	"app/handlers/inventorypages"
	"go.laravel.com/web"
)

func Show(r *web.Request) *web.Response { return inventorypages.Index(r) }
