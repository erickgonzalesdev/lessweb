// Package model is the note the starter stores and renders.
package model

import "time"

// Note is one piece of writing in the library.
type Note struct {
	ID      int
	Title   string
	Body    string
	Created time.Time
	Read    bool
	Tags    []string
}
