// Package web is the starter HTTP server.
package web

import (
	"bytes"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"

	"github.com/erickgonzalesdev/lessweb/components"
	"github.com/erickgonzalesdev/lessweb/internal/model"
	"github.com/erickgonzalesdev/lessweb/internal/store"
)

const (
	maxTitle = 200
	maxBody  = 20000
)

// Page is the view model for every template.
type Page struct {
	Title      string
	Page       string
	Path       string
	Theme      string
	Query      string
	Tag        string
	Notes      []model.Note
	Note       model.Note
	Error      string
	DraftTitle string
	DraftBody  string
	DraftTags  string
}

// Server serves the starter.
type Server struct {
	store *store.Store
	tmpl  *template.Template
	files fs.FS
}

// New parses templates from files and serves them with st.
func New(files fs.FS, st *store.Store) (*Server, error) {
	tmpl, err := template.New("lessweb").Funcs(template.FuncMap{
		"excerpt":    func(s string) string { return components.Excerpt(s, 120) },
		"minutes":    components.ReadingMinutes,
		"paragraphs": components.Paragraphs,
	}).ParseFS(files, "templates/*.html", "components/*.html")
	if err != nil {
		return nil, err
	}
	return &Server{store: st, tmpl: tmpl, files: files}, nil
}

// Handler is the application router.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", s.library)
	mux.HandleFunc("GET /items", s.items)
	mux.HandleFunc("POST /items", s.create)
	mux.HandleFunc("GET /items/{id}", s.reader)
	mux.HandleFunc("POST /items/{id}/read", s.markRead)
	mux.HandleFunc("GET /components", s.gallery)
	mux.HandleFunc("POST /theme", s.theme)
	mux.HandleFunc("GET /static/", s.static)
	mux.HandleFunc("GET /favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ww := &statusWriter{ResponseWriter: w, code: http.StatusOK}
		mux.ServeHTTP(ww, r)
		log.Printf("%s %s %d", r.Method, r.URL.RequestURI(), ww.code)
	})
}

func (s *Server) library(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	tag := strings.TrimSpace(r.URL.Query().Get("tag"))
	p := s.page(r, "Library", "library")
	p.Query = q
	p.Tag = tag
	p.Notes = s.store.List(q, tag)
	s.render(w, http.StatusOK, "library", p)
}

func (s *Server) items(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if !htmx(r) {
		http.Redirect(w, r, libraryURL(q), http.StatusSeeOther)
		return
	}
	w.Header().Set("HX-Push-Url", libraryURL(q))
	p := s.page(r, "Library", "library")
	p.Query = q
	p.Notes = s.store.List(q, "")
	s.render(w, http.StatusOK, "list", p)
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	title := strings.TrimSpace(r.FormValue("title"))
	body := strings.TrimSpace(r.FormValue("body"))
	tags := parseTags(r.FormValue("tags"))
	if title == "" || body == "" || len([]rune(title)) > maxTitle || len([]rune(body)) > maxBody {
		p := s.page(r, "Library", "library")
		p.Notes = s.store.List("", "")
		p.Error = "Title and text are required."
		p.DraftTitle = title
		p.DraftBody = body
		p.DraftTags = strings.TrimSpace(r.FormValue("tags"))
		if len([]rune(title)) > maxTitle || len([]rune(body)) > maxBody {
			p.Error = "Title or text is too long."
		}
		if htmx(r) {
			w.Header().Set("HX-Retarget", "#form-error")
			w.Header().Set("HX-Reswap", "outerHTML")
			s.render(w, http.StatusUnprocessableEntity, "form_error", p)
			return
		}
		s.render(w, http.StatusUnprocessableEntity, "library", p)
		return
	}
	s.store.Add(title, body, tags)
	if htmx(r) {
		w.Header().Set("HX-Push-Url", "/")
		p := s.page(r, "Library", "library")
		p.Notes = s.store.List("", "")
		s.render(w, http.StatusOK, "list", p)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (s *Server) reader(w http.ResponseWriter, r *http.Request) {
	n, ok := s.note(r)
	if !ok {
		s.notFound(w, r)
		return
	}
	p := s.page(r, n.Title, "library")
	p.Note = n
	s.render(w, http.StatusOK, "reader", p)
}

func (s *Server) markRead(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(r.PathValue("id"))
	if !ok {
		s.notFound(w, r)
		return
	}
	n, ok := s.store.MarkRead(id)
	if !ok {
		s.notFound(w, r)
		return
	}
	if htmx(r) {
		p := s.page(r, n.Title, "reader")
		p.Note = n
		s.render(w, http.StatusOK, "read_state", p)
		return
	}
	http.Redirect(w, r, "/items/"+strconv.Itoa(id), http.StatusSeeOther)
}

func (s *Server) gallery(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "Components", "components")
	s.render(w, http.StatusOK, "gallery", p)
}

func (s *Server) theme(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	theme := r.FormValue("theme")
	switch theme {
	case "light", "dark", "system":
	default:
		http.Error(w, "unknown theme", http.StatusBadRequest)
		return
	}
	http.SetCookie(w, &http.Cookie{
		Name:     "theme",
		Value:    theme,
		Path:     "/",
		MaxAge:   365 * 24 * 60 * 60,
		SameSite: http.SameSiteLaxMode,
		HttpOnly: true,
	})
	http.Redirect(w, r, safeNext(r.FormValue("next")), http.StatusSeeOther)
}

func (s *Server) static(w http.ResponseWriter, r *http.Request) {
	p := strings.TrimPrefix(r.URL.Path, "/static/")
	p = path.Clean(p)
	if p == "." || strings.HasPrefix(p, "../") || strings.Contains(p, "..") {
		http.NotFound(w, r)
		return
	}
	var name string
	switch {
	case strings.HasPrefix(p, "css/"):
		name = path.Join("design", strings.TrimPrefix(p, "css/"))
	case strings.HasPrefix(p, "js/"), strings.HasPrefix(p, "fonts/"):
		name = path.Join("static", p)
	default:
		http.NotFound(w, r)
		return
	}
	f, err := s.files.Open(name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || st.IsDir() {
		http.NotFound(w, r)
		return
	}
	rs, ok := f.(io.ReadSeeker)
	if !ok {
		http.Error(w, "file", http.StatusInternalServerError)
		return
	}
	http.ServeContent(w, r, st.Name(), st.ModTime(), rs)
}

func (s *Server) notFound(w http.ResponseWriter, r *http.Request) {
	p := s.page(r, "Not found", "")
	s.render(w, http.StatusNotFound, "notfound", p)
}

func (s *Server) note(r *http.Request) (model.Note, bool) {
	id, ok := parseID(r.PathValue("id"))
	if !ok {
		return model.Note{}, false
	}
	return s.store.Get(id)
}

func (s *Server) page(r *http.Request, title, name string) Page {
	return Page{
		Title: title,
		Page:  name,
		Path:  requestPath(r),
		Theme: themeOf(r),
	}
}

func (s *Server) render(w http.ResponseWriter, status int, name string, p Page) {
	var buf bytes.Buffer
	if err := s.tmpl.ExecuteTemplate(&buf, name, p); err != nil {
		log.Printf("template %s: %v", name, err)
		http.Error(w, "template error", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func htmx(r *http.Request) bool {
	return r.Header.Get("HX-Request") == "true"
}

func themeOf(r *http.Request) string {
	c, err := r.Cookie("theme")
	if err != nil {
		return "system"
	}
	switch c.Value {
	case "light", "dark", "system":
		return c.Value
	default:
		return "system"
	}
}

func requestPath(r *http.Request) string {
	if r.URL.RawQuery == "" {
		return r.URL.Path
	}
	return r.URL.Path + "?" + r.URL.RawQuery
}

func libraryURL(q string) string {
	if q == "" {
		return "/"
	}
	return "/?q=" + url.QueryEscape(q)
}

func safeNext(next string) string {
	if next == "" || !strings.HasPrefix(next, "/") || strings.HasPrefix(next, "//") || strings.Contains(next, "://") || strings.ContainsAny(next, "\\\r\n") {
		return "/"
	}
	return next
}

func parseTags(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\n' || r == '\t'
	})
	out := make([]string, 0, len(fields))
	seen := map[string]bool{}
	for _, f := range fields {
		f = strings.ToLower(strings.Trim(f, "#"))
		if !tagOK(f) || seen[f] {
			continue
		}
		seen[f] = true
		out = append(out, f)
		if len(out) == 5 {
			break
		}
	}
	return out
}

func tagOK(s string) bool {
	if s == "" || len(s) > 24 {
		return false
	}
	for i, r := range s {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
		case r == '-' && i > 0:
		default:
			return false
		}
	}
	return true
}

func parseID(s string) (int, bool) {
	id, err := strconv.Atoi(s)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

type statusWriter struct {
	http.ResponseWriter
	code int
}

func (w *statusWriter) WriteHeader(code int) {
	w.code = code
	w.ResponseWriter.WriteHeader(code)
}
