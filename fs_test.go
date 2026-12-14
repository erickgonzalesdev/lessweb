package lessweb

import "testing"

func TestFilesPresent(t *testing.T) {
	for _, name := range []string{
		"design/tokens.css",
		"design/base.css",
		"static/js/htmx.min.js",
		"static/js/library.js",
		"static/fonts/geist-latin.woff2",
		"static/fonts/instrument-serif-latin.woff2",
		"templates/library.html",
		"components/item.html",
	} {
		if _, err := Files.ReadFile(name); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}
}
