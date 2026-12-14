package notes

import (
	"net/http"
	"net/url"
	"strings"

	"go.laravel.com/web"

	stored "app/notes"
	"app/page"
	"app/services"
)

const (
	maxTitle = 200
	maxBody  = 20000
)

type input struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	Tags  string `json:"tags"`
}

func Index(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	p := page.New(r, "Library", "library")
	p.Query = q
	p.Tag = tag
	p.Mine = r.URL.Query().Get("mine") == "1" && p.User.ID != ""
	notes, err := services.From(r).Notes.List(q, tag, p.User.ID, p.Mine)
	if err != nil {
		return web.Fail(err)
	}
	p.Notes = notes
	return web.View("library", p)
}

func Items(r *web.Request) *web.Response {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	mine := r.URL.Query().Get("mine") == "1"
	if !htmx(r) {
		return web.Redirect(libraryURL(q, mine)).WithStatus(http.StatusSeeOther)
	}
	p := page.New(r, "Library", "library")
	p.Query = q
	p.Mine = r.URL.Query().Get("mine") == "1" && p.User.ID != ""
	notes, err := services.From(r).Notes.List(q, "", p.User.ID, p.Mine)
	if err != nil {
		return web.Fail(err)
	}
	p.Notes = notes
	return web.View("list", p).WithHeader("HX-Push-Url", libraryURL(q, p.Mine))
}

func Store(r *web.Request) *web.Response {
	in, err := r.Bind[input]()
	if err != nil {
		return web.Fail(err)
	}
	title := strings.TrimSpace(in.Title)
	body := strings.TrimSpace(in.Body)
	tags := stored.ParseTags(in.Tags)
	if title == "" || body == "" || len([]rune(title)) > maxTitle || len([]rune(body)) > maxBody {
		p := page.New(r, "Library", "library")
		p.Error = "Title and text are required."
		if len([]rune(title)) > maxTitle || len([]rune(body)) > maxBody {
			p.Error = "Title or text is too long."
		}
		p.DraftTitle = title
		p.DraftBody = body
		p.DraftTags = strings.TrimSpace(in.Tags)
		notes, err := services.From(r).Notes.List("", "", p.User.ID, false)
		if err != nil {
			return web.Fail(err)
		}
		p.Notes = notes
		if htmx(r) {
			return web.View("form_error", p).
				WithStatus(http.StatusUnprocessableEntity).
				WithHeader("HX-Retarget", "#form-error").
				WithHeader("HX-Reswap", "outerHTML")
		}
		return web.View("library", p).WithStatus(http.StatusUnprocessableEntity)
	}
	if _, err := services.From(r).Notes.Add(title, body, tags, page.New(r, "", "").User.ID); err != nil {
		return web.Fail(err)
	}
	if htmx(r) {
		p := page.New(r, "Library", "library")
		notes, err := services.From(r).Notes.List("", "", p.User.ID, false)
		if err != nil {
			return web.Fail(err)
		}
		p.Notes = notes
		return web.View("list", p).WithHeader("HX-Push-Url", "/")
	}
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func Show(r *web.Request) *web.Response {
	viewer := page.New(r, "", "").User.ID
	n, ok, err := services.From(r).Notes.Get(r.PathValue("id"), viewer)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return missing(r)
	}
	p := page.New(r, n.Title, "library")
	p.Note = n
	return web.View("reader", p)
}

func Read(r *web.Request) *web.Response {
	id := r.PathValue("id")
	n, ok, err := services.From(r).Notes.MarkRead(id, page.New(r, "", "").User.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return missing(r)
	}
	if htmx(r) {
		p := page.New(r, n.Title, "reader")
		p.Note = n
		return web.View("read_state", p)
	}
	return web.Redirect("/items/" + id).WithStatus(http.StatusSeeOther)
}

func missing(r *web.Request) *web.Response {
	return web.View("notfound", page.New(r, "Not found", "")).WithStatus(http.StatusNotFound)
}

func htmx(r *web.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func libraryURL(q string, mine bool) string {
	v := url.Values{}
	if q != "" {
		v.Set("q", q)
	}
	if mine {
		v.Set("mine", "1")
	}
	if len(v) == 0 {
		return "/"
	}
	return "/?" + v.Encode()
}
