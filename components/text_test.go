package components

import "testing"

func TestExcerpt(t *testing.T) {
	if got := Excerpt("  short   text ", 40); got != "short text" {
		t.Fatalf("got %q", got)
	}
	got := Excerpt("one two three four five", 10)
	if got != "one two…" && got != "one two t…" {
		// Word boundary is preferred when it falls after a third of the limit.
		if !stringsHasSuffix(got, "…") {
			t.Fatalf("got %q", got)
		}
	}
	long := "alpha beta gamma delta epsilon"
	got = Excerpt(long, 16)
	if got == long || !stringsHasSuffix(got, "…") {
		t.Fatalf("got %q", got)
	}
}

func stringsHasSuffix(s, suf string) bool {
	return len(s) >= len(suf) && s[len(s)-len(suf):] == suf
}

func TestReadingMinutes(t *testing.T) {
	if ReadingMinutes("just a few words") != 1 {
		t.Fatal("floor")
	}
	words := make([]string, 400)
	for i := range words {
		words[i] = "word"
	}
	body := ""
	for i, w := range words {
		if i > 0 {
			body += " "
		}
		body += w
	}
	if ReadingMinutes(body) != 2 {
		t.Fatalf("got %d", ReadingMinutes(body))
	}
}

func TestParagraphs(t *testing.T) {
	got := Paragraphs("First line\nstill first.\n\nSecond.\n\n")
	if len(got) != 2 || got[0] != "First line still first." || got[1] != "Second." {
		t.Fatalf("%#v", got)
	}
	crlf := Paragraphs("The first line of the page.\r\n\r\nThe second paragraph stays separate.")
	if len(crlf) != 2 || crlf[0] != "The first line of the page." || crlf[1] != "The second paragraph stays separate." {
		t.Fatalf("%#v", crlf)
	}
}
