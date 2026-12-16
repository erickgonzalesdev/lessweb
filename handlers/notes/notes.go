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

func Write(r *web.Request) *web.Response {
	return web.View("write", page.New(r, "Write", "write"))
}

func Save(r *web.Request) *web.Response {
	title, body, tags, rawTags, msg, err := draft(r)
	if err != nil {
		return web.Fail(err)
	}
	if msg != "" {
		p := page.New(r, "Write", "write")
		p.Error = msg
		p.DraftTitle = title
		p.DraftBody = body
		p.DraftTags = rawTags
		return web.View("write", p).WithStatus(http.StatusUnprocessableEntity)
	}
	n, err := services.From(r).Notes.Add(title, body, tags, page.New(r, "", "").User.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Redirect("/items/" + n.ID).WithStatus(http.StatusSeeOther)
}

func Edit(r *web.Request) *web.Response {
	p := page.New(r, "Edit", "library")
	n, ok, err := services.From(r).Notes.Get(r.PathValue("id"), p.User.ID)
	if err != nil {
		return web.Fail(err)
	}
	if !ok || !n.Mine {
		return missing(r)
	}
	p.Note = n
	p.DraftTitle = n.Title
	p.DraftBody = n.Body
	p.DraftTags = strings.Join(n.Tags, " ")
	return web.View("write", p)
}

func Revise(r *web.Request) *web.Response {
	p := page.New(r, "Edit", "library")
	title, body, tags, rawTags, msg, err := draft(r)
	if err != nil {
		return web.Fail(err)
	}
	id := r.PathValue("id")
	if msg != "" {
		n, ok, err := services.From(r).Notes.Get(id, p.User.ID)
		if err != nil {
			return web.Fail(err)
		}
		if !ok || !n.Mine {
			return missing(r)
		}
		p.Note = n
		p.Error = msg
		p.DraftTitle = title
		p.DraftBody = body
		p.DraftTags = rawTags
		return web.View("write", p).WithStatus(http.StatusUnprocessableEntity)
	}
	n, ok, err := services.From(r).Notes.Update(id, p.User.ID, title, body, tags)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		return missing(r)
	}
	return web.Redirect("/items/" + n.ID).WithStatus(http.StatusSeeOther)
}

func Store(r *web.Request) *web.Response {
	title, body, tags, rawTags, msg, err := draft(r)
	if err != nil {
		return web.Fail(err)
	}
	if msg != "" {
		p := page.New(r, "Library", "library")
		p.Error = msg
		p.DraftTitle = title
		p.DraftBody = body
		p.DraftTags = rawTags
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

func draft(r *web.Request) (title, body string, tags []string, rawTags, msg string, err error) {
	in, err := r.Bind[input]()
	if err != nil {
		return "", "", nil, "", "", err
	}
	title = strings.TrimSpace(in.Title)
	body = strings.TrimSpace(in.Body)
	rawTags = strings.TrimSpace(in.Tags)
	tags = stored.ParseTags(rawTags)
	switch {
	case title == "" || body == "":
		msg = "Title and text are required."
	case len([]rune(title)) > maxTitle || len([]rune(body)) > maxBody:
		msg = "Title or text is too long."
	}
	return title, body, tags, rawTags, msg, nil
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
