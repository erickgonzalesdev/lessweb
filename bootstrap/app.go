package bootstrap

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"app/components"
	"app/resources"
	"app/routes"
	"app/services"
)

func Options() laravel.Options {
	return laravel.Options{
		Routes: laravel.Routes{
			Web:    routes.Web,
			Health: "/up",
		},
		// The library changes under the reader. no-store keeps the Back button
		// from restoring the list from before the last write.
		Middleware: func(m *laravel.Middleware, cfg *config.Config) {
			m.Web.Append(web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
				res := next(r)
				if res != nil && res.Header.Get("Cache-Control") == "" {
					res.Header.Set("Cache-Control", "no-store")
				}
				return res
			}))
		},
		Views: resources.Views,
		ViewFuncs: func(context.Context) template.FuncMap {
			return template.FuncMap{
				"excerpt":    components.Excerpt,
				"minutes":    components.ReadingMinutes,
				"paragraphs": components.Paragraphs,
			}
		},
		Services: laravel.BuildServices(services.New),
	}
}
