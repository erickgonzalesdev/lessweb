package account

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/notes"
	"app/page"
	"app/services"
)

type input struct {
	Email    string `json:"email"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Next     string `json:"next"`
}

func SignIn(r *web.Request) *web.Response {
	if page.New(r, "", "").User.ID != "" {
		return web.Redirect("/").WithStatus(http.StatusSeeOther)
	}
	p := page.New(r, "Sign in", "account")
	return web.View("signin", p)
}

func Register(r *web.Request) *web.Response {
	if page.New(r, "", "").User.ID != "" {
		return web.Redirect("/").WithStatus(http.StatusSeeOther)
	}
	p := page.New(r, "Register", "account")
	return web.View("register", p)
}

func Create(r *web.Request) *web.Response {
	in, err := r.Bind[input]()
	if err != nil {
		return web.Fail(err)
	}
	user, err := services.From(r).Notes.Register(in.Email, in.Password, in.Name)
	if err != nil {
		p := page.New(r, "Register", "account")
		p.Error = accountError(err)
		p.DraftName = in.Name
		p.DraftEmail = in.Email
		return web.View("register", p).WithStatus(http.StatusUnprocessableEntity)
	}
	r.Session().Put("user_id", user.ID)
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func Store(r *web.Request) *web.Response {
	in, err := r.Bind[input]()
	if err != nil {
		return web.Fail(err)
	}
	user, ok, err := services.From(r).Notes.Authenticate(in.Email, in.Password)
	if err != nil {
		return web.Fail(err)
	}
	if !ok {
		p := page.New(r, "Sign in", "account")
		p.Error = "Email or password is wrong."
		p.DraftEmail = in.Email
		return web.View("signin", p).WithStatus(http.StatusUnprocessableEntity)
	}
	r.Session().Put("user_id", user.ID)
	return web.Redirect(notes.SafeNext(in.Next)).WithStatus(http.StatusSeeOther)
}

func Destroy(r *web.Request) *web.Response {
	r.Session().Forget("user_id")
	return web.Redirect("/").WithStatus(http.StatusSeeOther)
}

func Guide(r *web.Request) *web.Response {
	return web.View("guide", page.New(r, "Guide", "guide"))
}

func accountError(err error) string {
	switch {
	case errors.Is(err, notes.ErrAccountEmail):
		return "Use an email address."
	case errors.Is(err, notes.ErrAccountPassword):
		return "Use a password of 8 to 72 characters."
	case errors.Is(err, notes.ErrAccountExists):
		return "That email already has an account."
	case errors.Is(err, notes.ErrAccountName):
		return "Name is too long."
	default:
		return "The account could not be saved."
	}
}
