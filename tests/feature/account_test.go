package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"app/tests"
)

func TestGuideAndAccount(t *testing.T) {
	client := tests.New(t)

	guide := client.Get("/guide")
	guide.AssertOK().AssertSee("A website").AssertSee("motherfuckingwebsite.com")
	guide.AssertSee("Georgia").AssertSee("No typeface file is shipped.")
	guide.AssertSeeHTML(`href="https://motherfuckingwebsite.com/"`)
	guide.AssertSee("werc").AssertSee("no second menu")
	guide.AssertSeeHTML(`href="https://werc.cat-v.org/"`)

	bad := client.WithoutRedirects().Post("/register", url.Values{
		"email": {"ada@example.com"}, "password": {"short"},
	})
	bad.AssertUnprocessable().AssertSee("8 to 72")

	created := client.WithoutRedirects().Post("/register", url.Values{
		"name": {"Ada"}, "email": {"Ada@Example.com"}, "password": {"correct horse"},
	})
	created.AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/")

	home := client.Get("/")
	home.AssertOK().AssertSee("ada@example.com").AssertSee("Mine")

	added := client.WithHeader("HX-Request", "true").Post("/items", url.Values{
		"title": {"Only Ada"}, "body": {"Not on the shelf."},
	})
	added.AssertOK().AssertSee("Only Ada").AssertSee("yours")

	client.Post("/logout", nil)
	guest := client.Get("/")
	guest.AssertOK().AssertDontSee("Only Ada").AssertSee("HTML first").AssertSee("Sign in")

	client.WithoutRedirects().Post("/sign-in", url.Values{
		"email": {"ada@example.com"}, "password": {"correct horse"}, "next": {"/"},
	}).AssertStatus(http.StatusSeeOther)

	mine := client.Get("/?mine=1")
	mine.AssertOK().AssertSee("Only Ada").AssertDontSee("HTML first")
}
