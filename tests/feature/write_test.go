package feature_test

import (
	"net/http"
	"net/url"
	"testing"

	"app/tests"
)

func TestWriteAndEdit(t *testing.T) {
	client := tests.New(t)

	client.Get("/write").AssertOK().AssertSee("A blank line starts a paragraph.")

	empty := client.Post("/write", url.Values{"title": {""}, "body": {""}})
	empty.AssertUnprocessable().AssertSee("Title and text are required.")

	page := client.Post("/write", url.Values{
		"title": {"A page"},
		"body":  {"First paragraph.\r\n\r\nSecond paragraph."},
		"tags":  {"reading"},
	})
	page.AssertOK().AssertSee("A page").AssertSee("Second paragraph.")
	page.AssertDontSee("First paragraph. Second paragraph.")
	page.AssertSeeHTML(`Library</a> / A page`)
	page.AssertDontSee("Edit")

	client.WithoutRedirects().Post("/register", url.Values{
		"email": {"ada@example.com"}, "password": {"correct horse"},
	}).AssertStatus(http.StatusSeeOther)

	written := client.Post("/write", url.Values{
		"title": {"Only the page"},
		"body":  {"Kept with the account."},
	})
	written.AssertOK().AssertSee("Only the page").AssertSeeHTML(">Edit</a>")
	written.AssertSeeHTML(`Library</a> / Only the page / <a`)
	id := noteID(t, written.Body)

	edit := client.Get("/items/" + id + "/edit")
	edit.AssertOK().AssertSeeHTML(`Library</a> / <a href="/items/` + id + `">Only the page</a> / Edit`)
	edit.AssertSeeHTML(`<a href="/" aria-current="page">Library</a>`)

	edited := client.Post("/items/"+id, url.Values{
		"title": {"Only the page"},
		"body":  {"Rewritten on the page."},
	})
	edited.AssertOK().AssertSee("Rewritten on the page.").AssertDontSee("Kept with the account.")

	client.Post("/logout", nil)
	client.Get("/items/" + id + "/edit").AssertNotFound()
	client.Post("/items/"+id, url.Values{
		"title": {"Stolen"},
		"body":  {"No."},
	}).AssertStatus(http.StatusNotFound)
	client.Get("/").AssertSee("A page").AssertDontSee("Only the page")
}
