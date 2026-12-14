package routes

import (
	"net/http"

	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/account"
	"app/handlers/components"
	"app/handlers/notes"
	"app/handlers/theme"
	"app/page"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", notes.Index)
	route.Get("/write", notes.Write)
	route.Post("/write", notes.Save)
	route.Get("/items", notes.Items)
	route.Post("/items", notes.Store)
	route.Get("/items/{id}/edit", notes.Edit)
	route.Post("/items/{id}", notes.Revise)
	route.Get("/items/{id}", notes.Show)
	route.Post("/items/{id}/read", notes.Read)
	route.Get("/guide", account.Guide)
	route.Get("/sign-in", account.SignIn)
	route.Post("/sign-in", account.Store)
	route.Get("/register", account.Register)
	route.Post("/register", account.Create)
	route.Post("/logout", account.Destroy)
	route.Get("/components", components.Show)
	route.Post("/theme", theme.Update)
	route.Get("/favicon.ico", func(*web.Request) *web.Response {
		return web.NoContent()
	})
	route.Fallback(func(r *web.Request) *web.Response {
		return web.View("notfound", page.New(r, "Not found", "")).WithStatus(http.StatusNotFound)
	})
}
