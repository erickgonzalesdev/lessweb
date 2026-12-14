// Package model is the note the starter stores and renders.
package model

import "time"

// Note is one piece of writing in the library.
type Note struct {
	ID      int       `json:"id"`
	Title   string    `json:"title"`
	Body    string    `json:"body"`
	Created time.Time `json:"created"`
	Read    bool      `json:"read"`
	Tags    []string  `json:"tags"`
}
