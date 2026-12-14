package bootstrap

import (
	"context"
	"html/template"
	"net/url"
	"os"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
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
			// Production rejects hosts other than APP_URL. Railway's public
			// name is not that default, and its health check still uses localhost.
			m.Replace(middleware.TrustHosts{Hosts: trustedHosts(cfg)})
			if os.Getenv("RAILWAY_ENVIRONMENT") != "" {
				m.Proxies = []string{"*"}
			}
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

// trustedHosts allows the configured application URL, local health checks,
// and Railway's public and private names.
func trustedHosts(cfg *config.Config) []string {
	hosts := []string{
		"localhost",
		"127.0.0.1",
		"::1",
		"*.up.railway.app",
		"*.railway.internal",
	}
	if host := hostname(cfg.App.URL); host != "" {
		hosts = append(hosts, host, "*."+host)
	}
	for _, name := range []string{"RAILWAY_PUBLIC_DOMAIN", "RAILWAY_PRIVATE_DOMAIN"} {
		if host := strings.ToLower(strings.TrimSpace(os.Getenv(name))); host != "" {
			hosts = append(hosts, host)
		}
	}
	return hosts
}

func hostname(raw string) string {
	parsed, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(parsed.Hostname())
}
