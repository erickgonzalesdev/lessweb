package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/erickgonzalesdev/lessweb/internal/store"
)

func newHandler(t *testing.T) http.Handler {
	t.Helper()
	s, err := New(os.DirFS("../.."), store.Seed())
	if err != nil {
		t.Fatal(err)
	}
	return s.Handler()
}

func do(t *testing.T, h http.Handler, method, target string, body url.Values, hx bool) *httptest.ResponseRecorder {
	t.Helper()
	var rdr io.Reader
	if body != nil {
		rdr = strings.NewReader(body.Encode())
	}
	req := httptest.NewRequest(method, target, rdr)
	if body != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if hx {
		req.Header.Set("HX-Request", "true")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLibraryAndFilter(t *testing.T) {
	h := newHandler(t)
	res := do(t, h, http.MethodGet, "/", nil, false)
	if res.Code != http.StatusOK {
		t.Fatalf("status %d", res.Code)
	}
	body := res.Body.String()
	for _, title := range []string{"HTML first", "Measure and silence", "Type does the work", "Every element earns its place"} {
		if !strings.Contains(body, title) {
			t.Fatalf("missing %q", title)
		}
	}
	if strings.Contains(body, "data-theme=") {
		t.Fatal("system theme should not set data-theme")
	}
	if !strings.Contains(body, `class="tag"`) || !strings.Contains(body, `href="/?tag=html"`) {
		t.Fatal("expected tags on the library list")
	}
	exact := do(t, h, http.MethodGet, "/?tag=reading", nil, false)
	exactBody := exact.Body.String()
	if !strings.Contains(exactBody, "Measure and silence") || strings.Contains(exactBody, "Type does the work") {
		t.Fatal("exact tag filter failed")
	}
	byTag := do(t, h, http.MethodGet, "/?q=design", nil, false)
	if !strings.Contains(byTag.Body.String(), "Every element earns its place") || strings.Contains(byTag.Body.String(), "HTML first") {
		t.Fatal("tag filter failed")
	}

	frag := do(t, h, http.MethodGet, "/items?q=sixty-five", nil, true)
	if frag.Code != http.StatusOK {
		t.Fatal(frag.Code)
	}
	if frag.Header().Get("HX-Push-Url") != "/?q=sixty-five" {
		t.Fatal(frag.Header().Get("HX-Push-Url"))
	}
	fb := frag.Body.String()
	if !strings.Contains(fb, "Measure and silence") || strings.Contains(fb, "HTML first") || strings.Contains(fb, "<html") {
		t.Fatalf("fragment %s", fb)
	}
	if strings.Contains(fb, "No notes match.") {
		t.Fatal("unexpected empty")
	}

	plain := do(t, h, http.MethodGet, "/items?q=sixty-five", nil, false)
	if plain.Code != http.StatusSeeOther || plain.Header().Get("Location") != "/?q=sixty-five" {
		t.Fatalf("%d %s", plain.Code, plain.Header().Get("Location"))
	}

	empty := do(t, h, http.MethodGet, "/items?q=zzzz-no-such-note", nil, true)
	if !strings.Contains(empty.Body.String(), "No notes match.") {
		t.Fatal(empty.Body.String())
	}
}

func TestCreateReadAndEscape(t *testing.T) {
	h := newHandler(t)
	bad := do(t, h, http.MethodPost, "/items", url.Values{"title": {""}, "body": {""}}, false)
	if bad.Code != http.StatusUnprocessableEntity || !strings.Contains(bad.Body.String(), "Title and text are required.") {
		t.Fatalf("%d %s", bad.Code, bad.Body.String())
	}

	hxBad := do(t, h, http.MethodPost, "/items", url.Values{"title": {"x"}, "body": {""}}, true)
	if hxBad.Code != http.StatusUnprocessableEntity {
		t.Fatal(hxBad.Code)
	}
	if hxBad.Header().Get("HX-Retarget") != "#form-error" {
		t.Fatal(hxBad.Header().Get("HX-Retarget"))
	}
	if strings.Contains(hxBad.Body.String(), "<html") {
		t.Fatal("error fragment should not be a document")
	}

	created := do(t, h, http.MethodPost, "/items", url.Values{
		"title": {"<script>alert(1)</script>"},
		"body":  {"Kept on the shelf.\n\nSecond paragraph."},
	}, true)
	if created.Code != http.StatusOK {
		t.Fatal(created.Code, created.Body.String())
	}
	if created.Header().Get("HX-Push-Url") != "/" {
		t.Fatal(created.Header().Get("HX-Push-Url"))
	}
	cb := created.Body.String()
	if strings.Contains(cb, "<script>alert") || !strings.Contains(cb, "&lt;script&gt;") {
		t.Fatalf("escape failed: %s", cb)
	}

	page := do(t, h, http.MethodGet, "/items/5", nil, false)
	if page.Code != http.StatusOK {
		t.Fatal(page.Code)
	}
	pb := page.Body.String()
	if !strings.Contains(pb, "Kept on the shelf.") || !strings.Contains(pb, "Second paragraph.") {
		t.Fatal(pb)
	}
	if !strings.Contains(pb, `<a href="/" aria-current="page">Library</a>`) {
		t.Fatal("reader should keep Library current")
	}
	if !strings.Contains(pb, "Mark read") {
		t.Fatal("expected mark read")
	}

	marked := do(t, h, http.MethodPost, "/items/5/read", nil, true)
	if marked.Code != http.StatusOK || !strings.Contains(marked.Body.String(), "Read") || strings.Contains(marked.Body.String(), "Mark read") {
		t.Fatal(marked.Code, marked.Body.String())
	}
	again := do(t, h, http.MethodGet, "/items/5", nil, false)
	if strings.Contains(again.Body.String(), "Mark read") {
		t.Fatal("still unread")
	}

	redir := do(t, h, http.MethodPost, "/items", url.Values{"title": {"Plain"}, "body": {"Post"}}, false)
	if redir.Code != http.StatusSeeOther || redir.Header().Get("Location") != "/" {
		t.Fatalf("%d %s", redir.Code, redir.Header().Get("Location"))
	}
}

func TestThemeAndNotFound(t *testing.T) {
	h := newHandler(t)
	res := do(t, h, http.MethodPost, "/theme", url.Values{"theme": {"dark"}, "next": {"/components?x=1"}}, false)
	if res.Code != http.StatusSeeOther || res.Header().Get("Location") != "/components?x=1" {
		t.Fatalf("%d %s", res.Code, res.Header().Get("Location"))
	}
	cookies := res.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != "theme" || cookies[0].Value != "dark" {
		t.Fatalf("%v", cookies)
	}

	evil := do(t, h, http.MethodPost, "/theme", url.Values{"theme": {"light"}, "next": {"https://example.com"}}, false)
	if evil.Header().Get("Location") != "/" {
		t.Fatal(evil.Header().Get("Location"))
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.AddCookie(&http.Cookie{Name: "theme", Value: "dark"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if !strings.Contains(rec.Body.String(), `data-theme="dark"`) {
		t.Fatal("missing data-theme")
	}

	missing := do(t, h, http.MethodGet, "/items/999", nil, false)
	if missing.Code != http.StatusNotFound || !strings.Contains(missing.Body.String(), "Not found") {
		t.Fatal(missing.Code)
	}
	if do(t, h, http.MethodGet, "/items/nope", nil, false).Code != http.StatusNotFound {
		t.Fatal("bad id")
	}
}

func TestStaticAndGallery(t *testing.T) {
	h := newHandler(t)
	css := do(t, h, http.MethodGet, "/static/css/tokens.css", nil, false)
	if css.Code != http.StatusOK || !strings.Contains(css.Body.String(), "--bg: #ffffff;") {
		t.Fatalf("%d %s", css.Code, css.Body.String()[:80])
	}
	base := do(t, h, http.MethodGet, "/static/css/base.css", nil, false)
	if base.Code != http.StatusOK || !strings.Contains(base.Body.String(), `@import "tokens.css"`) {
		t.Fatal(base.Code)
	}
	if do(t, h, http.MethodGet, "/static/js/htmx.min.js", nil, false).Code != http.StatusOK {
		t.Fatal("htmx")
	}
	if do(t, h, http.MethodGet, "/static/fonts/geist-latin.woff2", nil, false).Code != http.StatusOK {
		t.Fatal("font")
	}
	trav := do(t, h, http.MethodGet, "/static/css/../../fs.go", nil, false)
	loc := trav.Header().Get("Location")
	if trav.Code == http.StatusMovedPermanently || trav.Code == http.StatusTemporaryRedirect || trav.Code == http.StatusPermanentRedirect {
		followed := do(t, h, http.MethodGet, loc, nil, false)
		if followed.Code != http.StatusNotFound || strings.Contains(followed.Body.String(), "package lessweb") {
			t.Fatalf("followed %s -> %d", loc, followed.Code)
		}
	} else if trav.Code != http.StatusNotFound {
		t.Fatalf("traversal status %d", trav.Code)
	}
	srv, err := New(os.DirFS("../.."), store.Seed())
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/static/css/tokens.css", nil)
	req.URL.Path = "/static/../fs.go"
	rec := httptest.NewRecorder()
	srv.static(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("direct traversal %d", rec.Code)
	}
	gal := do(t, h, http.MethodGet, "/components", nil, false)
	if gal.Code != http.StatusOK || !strings.Contains(gal.Body.String(), "Open dialog") {
		t.Fatal(gal.Code)
	}
}

func TestParseTags(t *testing.T) {
	got := parseTags(" HTML, reading\nhtml #type bad! -no")
	want := []string{"html", "reading", "type"}
	if len(got) != len(want) {
		t.Fatal(got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatal(got)
		}
	}
}

func TestSafeNext(t *testing.T) {
	for _, next := range []string{"", "//evil", "https://evil.test", `/\evil`, "/ok/../still"} {
		got := safeNext(next)
		if next == "/ok/../still" {
			if got != next {
				t.Fatalf("%q -> %q", next, got)
			}
			continue
		}
		if got != "/" {
			t.Fatalf("%q -> %q", next, got)
		}
	}
}
