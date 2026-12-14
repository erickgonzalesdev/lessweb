package page

import (
	"go.laravel.com/web"

	"app/notes"
	"app/services"
)

// Page is the data every view receives. List fragments use Notes. The reader uses Note.
type Page struct {
	Title      string
	Page       string
	Path       string
	Theme      string
	Query      string
	Tag        string
	Notes      []notes.Note
	Note       notes.Note
	Error      string
	DraftTitle string
	DraftBody  string
	DraftTags  string
	DraftName  string
	DraftEmail string
	User       notes.User
	Mine       bool
}

// New fills the fields that come from the request: title, current nav item, path, and theme.
func New(r *web.Request, title, name string) Page {
	theme := r.CookieValue("theme")
	switch theme {
	case "light", "dark", "system":
	default:
		theme = "system"
	}
	path := r.URL.Path
	if r.URL.RawQuery != "" {
		path += "?" + r.URL.RawQuery
	}
	p := Page{Title: title, Page: name, Path: path, Theme: theme}
	if id, ok := r.Session().Value[string]("user_id"); ok {
		user, found, err := services.From(r).Notes.FindUser(id)
		switch {
		case err != nil:
		case found:
			p.User = user
		default:
			r.Session().Forget("user_id")
		}
	}
	return p
}
