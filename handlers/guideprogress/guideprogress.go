package guideprogress

import (
	"go.laravel.com/web"

	"app/access"
)

func Update(r *web.Request) *web.Response {
	if !access.KnownGuide(r.PathValue("guide")) {
		return web.Abort(404)
	}
	form, err := r.Validate[access.GuideInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := access.SaveGuideFor(r, access.From(r), r.PathValue("guide"), form); err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]bool{"saved": true}).WithHeader("Cache-Control", "no-store")
}
