package store

import "testing"

func TestListFiltersAndCopies(t *testing.T) {
	s := Seed()
	all := s.List("")
	if len(all) != 4 {
		t.Fatalf("len %d", len(all))
	}
	if all[0].Title != "HTML first" {
		t.Fatalf("order %q", all[0].Title)
	}
	got := s.List("sixty-five")
	if len(got) != 1 || got[0].Title != "Measure and silence" {
		t.Fatalf("%+v", got)
	}
	got[0].Title = "changed"
	if again, _ := s.Get(3); again.Title != "Measure and silence" {
		t.Fatal("list returned a live element")
	}
}

func TestAddAndMarkRead(t *testing.T) {
	s := Seed()
	n := s.Add("Field note", "A sentence worth keeping.")
	if n.ID != 5 || n.Read {
		t.Fatalf("%+v", n)
	}
	if top := s.List(""); top[0].ID != 5 {
		t.Fatal("new note should be first")
	}
	marked, ok := s.MarkRead(5)
	if !ok || !marked.Read {
		t.Fatal(marked, ok)
	}
	if _, ok := s.MarkRead(99); ok {
		t.Fatal("missing id")
	}
}
