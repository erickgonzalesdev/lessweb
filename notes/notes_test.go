package notes

import (
	"errors"
	"testing"
)

func TestParseTags(t *testing.T) {
	got := ParseTags(" HTML, reading\nhtml #type bad! -no")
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
		got := SafeNext(next)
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

func TestStoreRoundTrip(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	all, err := store.List("", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 {
		t.Fatalf("seed count %d", len(all))
	}
	if all[0].Title != "HTML first" {
		t.Fatalf("newest seed is %q", all[0].Title)
	}

	reading, err := store.List("", "reading", "", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(reading) != 1 || reading[0].Title != "Measure and silence" {
		t.Fatalf("tag filter %+v", reading)
	}

	added, err := store.Add("Shelf", "Kept on the shelf.", []string{"html"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if added.ID == "" || added.Read {
		t.Fatalf("%+v", added)
	}
	got, ok, err := store.Get(added.ID, "")
	if err != nil || !ok || got.Title != "Shelf" {
		t.Fatalf("get %v %v %+v", err, ok, got)
	}
	marked, ok, err := store.MarkRead(added.ID, "")
	if err != nil || !ok || !marked.Read {
		t.Fatalf("read %v %v %+v", err, ok, marked)
	}
	if _, ok, err := store.Get("missing", ""); err != nil || ok {
		t.Fatalf("missing %v %v", err, ok)
	}
}

func TestAccountOwnsANote(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })

	ada, err := store.Register("Ada@Example.com", "correct horse", "Ada")
	if err != nil {
		t.Fatal(err)
	}
	if ada.Email != "ada@example.com" || ada.ID == "" {
		t.Fatalf("%+v", ada)
	}
	again, ok, err := store.Authenticate("ada@example.com", "correct horse")
	if err != nil || !ok || again.ID != ada.ID {
		t.Fatalf("auth %v %v %+v", err, ok, again)
	}
	if _, ok, err := store.Authenticate("ada@example.com", "nope"); err != nil || ok {
		t.Fatalf("bad password %v %v", err, ok)
	}
	if _, err := store.Register("ada@example.com", "correct horse", ""); !errors.Is(err, ErrAccountExists) {
		t.Fatal(err)
	}

	grace, err := store.Register("grace@example.com", "correct horse", "")
	if err != nil {
		t.Fatal(err)
	}
	private, err := store.Add("Only Ada", "Not on the shelf.", nil, ada.ID)
	if err != nil {
		t.Fatal(err)
	}
	shelf, err := store.List("", "", "", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, n := range shelf {
		if n.Title == "Only Ada" {
			t.Fatal("guest saw a private note")
		}
	}
	if _, ok, err := store.Get(private.ID, grace.ID); err != nil || ok {
		t.Fatalf("grace get %v %v", err, ok)
	}
	mine, err := store.List("", "", ada.ID, true)
	if err != nil || len(mine) != 1 || !mine[0].Mine || mine[0].Title != "Only Ada" {
		t.Fatalf("mine %+v %v", mine, err)
	}
	both, err := store.List("", "", ada.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(both) != len(shelf)+1 {
		t.Fatalf("ada sees %d, shelf %d", len(both), len(shelf))
	}
	changed, ok, err := store.Update(private.ID, ada.ID, "Still Ada", "Rewritten.", []string{"reading"})
	if err != nil || !ok || changed.Title != "Still Ada" || changed.Body != "Rewritten." {
		t.Fatalf("update %v %v %+v", err, ok, changed)
	}
	if _, ok, err := store.Update(private.ID, grace.ID, "Stolen", "No.", nil); err != nil || ok {
		t.Fatalf("grace update %v %v", err, ok)
	}
	if _, ok, err := store.Update(shelf[0].ID, ada.ID, "Shelf edit", "No.", nil); err != nil || ok {
		t.Fatalf("shelf update %v %v", err, ok)
	}
}
