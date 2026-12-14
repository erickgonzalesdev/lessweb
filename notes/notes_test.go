package notes

import (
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

	all, err := store.List("", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 4 {
		t.Fatalf("seed count %d", len(all))
	}
	if all[0].Title != "HTML first" {
		t.Fatalf("newest seed is %q", all[0].Title)
	}

	reading, err := store.List("", "reading")
	if err != nil {
		t.Fatal(err)
	}
	if len(reading) != 1 || reading[0].Title != "Measure and silence" {
		t.Fatalf("tag filter %+v", reading)
	}

	added, err := store.Add("Shelf", "Kept on the shelf.", []string{"html"})
	if err != nil {
		t.Fatal(err)
	}
	if added.ID == "" || added.Read {
		t.Fatalf("%+v", added)
	}
	got, ok, err := store.Get(added.ID)
	if err != nil || !ok || got.Title != "Shelf" {
		t.Fatalf("get %v %v %+v", err, ok, got)
	}
	marked, ok, err := store.MarkRead(added.ID)
	if err != nil || !ok || !marked.Read {
		t.Fatalf("read %v %v %+v", err, ok, marked)
	}
	if _, ok, err := store.Get("missing"); err != nil || ok {
		t.Fatalf("missing %v %v", err, ok)
	}
}
