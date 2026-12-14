package store

import "testing"

func TestListFiltersAndCopies(t *testing.T) {
	s := Seed()
	all := s.List("", "")
	if len(all) != 4 {
		t.Fatalf("len %d", len(all))
	}
	if all[0].Title != "HTML first" {
		t.Fatalf("order %q", all[0].Title)
	}
	got := s.List("sixty-five", "")
	if len(got) != 1 || got[0].Title != "Measure and silence" {
		t.Fatalf("%+v", got)
	}
	got = s.List("design", "")
	if len(got) != 1 || got[0].ID != 1 {
		t.Fatalf("text filter %+v", got)
	}
	got = s.List("", "reading")
	if len(got) != 1 || got[0].ID != 3 {
		t.Fatalf("exact tag %+v", got)
	}
	if got := s.List("reading", ""); len(got) < 2 {
		t.Fatal("text search for reading should still see the word in other notes")
	}
	got[0].Title = "changed"
	if again, _ := s.Get(3); again.Title != "Measure and silence" {
		t.Fatal("list returned a live element")
	}
}

func TestAddAndMarkRead(t *testing.T) {
	s := Seed()
	n := s.Add("Field note", "A sentence worth keeping.", []string{"notes"})
	if len(n.Tags) != 1 || n.Tags[0] != "notes" {
		t.Fatal(n.Tags)
	}
	if got := s.List("notes", ""); len(got) != 1 || got[0].ID != n.ID {
		t.Fatalf("%+v", got)
	}
	if n.ID != 5 || n.Read {
		t.Fatalf("%+v", n)
	}
	if top := s.List("", ""); top[0].ID != 5 {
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

func TestSnapshotRoundTrip(t *testing.T) {
	s := Seed()
	s.Add("Field note", "A sentence worth keeping.", []string{"notes"})
	s.MarkRead(4)
	raw, err := s.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	other := Seed()
	if err := other.Restore(raw); err != nil {
		t.Fatal(err)
	}
	if got := other.List("", ""); len(got) != 5 || got[0].Title != "Field note" {
		t.Fatalf("%+v", got)
	}
	n, ok := other.Get(4)
	if !ok || !n.Read {
		t.Fatal(n, ok)
	}
	added := other.Add("After", "Restored ids keep going.", nil)
	if added.ID != 6 {
		t.Fatal(added.ID)
	}
	if err := other.Restore([]byte(`{"next":1,"notes":[]}`)); err == nil {
		t.Fatal("empty snapshot should fail")
	}
	if got := other.List("", ""); len(got) != 6 || got[0].Title != "After" {
		t.Fatal("failed restore changed the library")
	}
}
