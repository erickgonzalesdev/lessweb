package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// New boots an isolated application. Each test gets its own PocketBase directory.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":              "testing",
			"APP_DEBUG":            "true",
			"BROADCAST_CONNECTION": "discard",
			"CACHE_STORE":          "memory",
			"DATABASE_URL":         "",
			"FEATURE_STORE":        "memory",
			"MAIL_MAILER":          "log",
			"OTEL_SDK_DISABLED":    "true",
			"PB_DATA":              t.TempDir(),
			"QUEUE_CONNECTION":     "sync",
			"SESSION_DRIVER":       "cookie",
		}),
	}, with...)
	return laraveltest.New(t, bootstrap.Options(), with...)
}
