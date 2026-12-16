package feature_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"app/tests"
)

func TestLibraryAndFilter(t *testing.T) {
	client := tests.New(t)

	res := client.Get("/")
	res.AssertOK().AssertHeader("Cache-Control", "no-store")
	for _, title := range []string{"HTML first", "Measure and silence", "Type does the work", "Every element earns its place"} {
		res.AssertSee(title)
	}
	res.AssertDontSeeHTML(`data-theme=`)
	res.AssertSeeHTML(`class="tag"`)
	res.AssertSeeHTML(`href="/?tag=html"`)

	exact := client.Get("/?tag=reading")
	exact.AssertOK().AssertSee("Measure and silence").AssertDontSee("Type does the work")

	byTag := client.Get("/?q=design")
	byTag.AssertOK().AssertSee("Every element earns its place").AssertDontSee("HTML first")

	frag := client.WithHeader("HX-Request", "true").Get("/items?q=sixty-five")
	frag.AssertOK().AssertHeader("HX-Push-Url", "/?q=sixty-five")
	frag.AssertSee("Measure and silence").AssertDontSee("HTML first").AssertDontSeeHTML("<html")

	plain := client.WithoutRedirects().Get("/items?q=sixty-five")
	plain.AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/?q=sixty-five")

	empty := client.WithHeader("HX-Request", "true").Get("/items?q=zzzz-no-such-note")
	empty.AssertOK().AssertSee("No notes match.")
}

func TestCreateReadAndEscape(t *testing.T) {
	client := tests.New(t)

	bad := client.WithoutRedirects().Post("/items", url.Values{"title": {""}, "body": {""}})
	bad.AssertUnprocessable().AssertSee("Title and text are required.").AssertSeeHTML("<html")

	hxBad := client.WithHeader("HX-Request", "true").Post("/items", url.Values{"title": {"x"}, "body": {""}})
	hxBad.AssertUnprocessable().AssertHeader("HX-Retarget", "#form-error").AssertDontSeeHTML("<html")

	created := client.WithHeader("HX-Request", "true").Post("/items", url.Values{
		"title": {"<script>alert(1)</script>"},
		"body":  {"Kept on the shelf.\n\nSecond paragraph."},
	})
	created.AssertOK().AssertHeader("HX-Push-Url", "/")
	created.AssertSeeHTML("&lt;script&gt;")
	created.AssertDontSeeHTML("<script>alert")

	id := noteID(t, created.Body)
	page := client.Get("/items/" + id)
	page.AssertOK().AssertSee("Kept on the shelf.").AssertSee("Second paragraph.")
	page.AssertSeeHTML(`<a href="/" aria-current="page">Library</a>`)
	page.AssertSee("Mark read")

	marked := client.WithHeader("HX-Request", "true").Post("/items/"+id+"/read", nil)
	marked.AssertOK().AssertSee("Read").AssertDontSee("Mark read")

	again := client.Get("/items/" + id)
	again.AssertOK().AssertDontSee("Mark read")

	redir := client.WithoutRedirects().Post("/items", url.Values{"title": {"Plain"}, "body": {"Post"}})
	redir.AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/")
}

func TestThemeAndNotFound(t *testing.T) {
	client := tests.New(t)

	res := client.WithoutRedirects().Post("/theme", url.Values{"theme": {"dark"}, "next": {"/components?x=1"}})
	res.AssertStatus(http.StatusSeeOther).AssertHeader("Location", "/components?x=1").AssertCookie("theme", "dark")

	evil := client.WithoutRedirects().Post("/theme", url.Values{"theme": {"light"}, "next": {"https://example.com"}})
	evil.AssertHeader("Location", "/")

	client.Post("/theme", url.Values{"theme": {"dark"}, "next": {"/"}})
	client.Get("/").AssertSeeHTML(`data-theme="dark"`)

	client.Get("/items/missing-note").AssertNotFound().AssertSee("Not found")
	client.Get("/no-such-page").AssertNotFound()
}

func TestStaticGalleryAndHealth(t *testing.T) {
	client := tests.New(t)

	css := client.Get("/static/css/tokens.css")
	css.AssertOK().AssertSee("--bg: #ffffff;").AssertSee("Georgia")
	css.AssertDontSee("Geist").AssertDontSee("Instrument Serif")
	client.Get("/static/css/base.css").AssertOK().AssertSee(`@import "tokens.css"`)
	client.Get("/static/js/htmx.min.js").AssertOK()
	client.Get("/static/fonts/geist-latin.woff2").AssertNotFound()
	client.Get("/components").AssertOK().AssertSee("Open dialog")
	client.Get("/up").AssertOK()
	client.Get("/favicon.ico").AssertNoContent()
}

var itemHref = regexp.MustCompile(`/items/([a-z0-9]+)`)

func noteID(t *testing.T, body string) string {
	t.Helper()
	m := itemHref.FindStringSubmatch(body)
	if m == nil {
		t.Fatalf("no note link in %s", body)
	}
	if strings.Contains(m[1], "html") {
		t.Fatal(m[1])
	}
	return m[1]
}
