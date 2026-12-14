package services

import (
	"context"
	"path/filepath"

	laravel "go.laravel.com"
	"go.laravel.com/config"

	"app/notes"
)

// Services is the application container. Notes is a PocketBase app that
// Laravel handlers read and write. PocketBase is not started as an HTTP
// server: Laravel owns the port, and the records live in its SQLite file.
type Services struct {
	Notes *notes.Store
}

func New(env *config.Env, app *laravel.App) Services {
	dir := env.String("PB_DATA", "")
	if dir == "" {
		dir = app.Config().App.StoragePath("pb_data")
	} else if !filepath.IsAbs(dir) {
		dir = filepath.Join(app.Config().App.BasePath, dir)
	}
	store, err := notes.Open(dir)
	if err != nil {
		panic(err)
	}
	return Services{Notes: store}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
