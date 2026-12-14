package feature_test

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/tests"
)

func TestProductionTrustsRailwayAndLocalHosts(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV":   "production",
		"APP_DEBUG": "false",
		"APP_URL":   "http://localhost",
	}))

	client.Get("http://lessweb-production.up.railway.app/").AssertOK().AssertSee("Library")
	client.Get("http://lessweb.railway.internal/up").AssertOK()
	client.Get("http://localhost/up").AssertOK()
	client.Get("http://evil.example/").AssertBadRequest()
}
