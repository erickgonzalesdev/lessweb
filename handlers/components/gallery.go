package components

import (
	"go.laravel.com/web"

	"app/page"
)

func Show(r *web.Request) *web.Response {
	return web.View("gallery", page.New(r, "Components", "components"))
}
