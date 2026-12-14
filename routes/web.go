package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/components"
	"app/handlers/notes"
	"app/handlers/theme"
	"app/page"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", notes.Index)
	route.Get("/items", notes.Items)
	route.Post("/items", notes.Store)
	route.Get("/items/{id}", notes.Show)
	route.Post("/items/{id}/read", notes.Read)
	route.Get("/components", components.Show)
	route.Post("/theme", theme.Update)
	route.Get("/favicon.ico", func(*web.Request) *web.Response {
		return web.NoContent()
	})
	route.Fallback(func(r *web.Request) *web.Response {
		return web.View("notfound", page.New(r, "Not found", "")).WithStatus(http.StatusNotFound)
	})
}
