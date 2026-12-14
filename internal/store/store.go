// Package store is an in-memory library for the starter.
package store

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/erickgonzalesdev/lessweb/internal/model"
)

// Store holds notes newest-first. It is safe for concurrent use.
type Store struct {
	mu    sync.Mutex
	next  int
	notes []model.Note
}

// Seed returns the starter library.
func Seed() *Store {
	notes := []model.Note{
		{
			ID:      4,
			Title:   "HTML first",
			Tags:    []string{"html"},
			Created: date(2026, 12, 12),
			Body: "The page is a form and a list. Submitting the form stores a note and returns the list. Filtering is a GET with a query string. Both work if the script never loads.\n\n" +
				"HTMX replaces the list or the read state in place. The response is HTML, not a JSON payload the client has to interpret. When that is enough, there is no reason to add a second representation.",
		},
		{
			ID:      3,
			Title:   "Measure and silence",
			Tags:    []string{"reading"},
			Created: date(2026, 12, 9),
			Body: "Long text wants a measure around sixty-five characters. Wider than that, the eye loses the start of the next line. Narrower, the rhythm breaks too often.\n\n" +
				"Whitespace is doing structural work. It groups a title with its paragraph and separates one note from the next. A line between them would only repeat what the space already said.",
		},
		{
			ID:      2,
			Title:   "Type does the work",
			Tags:    []string{"type"},
			Created: date(2026, 12, 5),
			Read:    true,
			Body: "Geist carries the interface: navigation, lists, forms, and metadata. Instrument Serif is reserved for reading, where a longer line and a softer rhythm help.\n\n" +
				"Weight marks the current place. A list title is medium when it is unread and regular when it has been read. Color stays near black and near white. Muted text is for metadata, not for hiding something a person needs.",
		},
		{
			ID:      1,
			Title:   "Every element earns its place",
			Tags:    []string{"design"},
			Created: date(2026, 12, 2),
			Read:    true,
			Body: "A screen is finished when nothing else can be removed. The test is practical: if the task still makes sense without the element, the element was decoration.\n\n" +
				"Borders, shadows, and icons tend to arrive in sets. One is added to match another, and the page gets louder without getting clearer. Hierarchy can come from size, weight, and the space between things.\n\n" +
				"This library keeps a single accent, and uses it for the action that matters. Everything else is text on a quiet ground.",
		},
	}
	return &Store{next: 5, notes: notes}
}

// List returns a copy of the notes that match query and tag.
// query matches title, body, or tags, ignoring case. An empty query matches all.
// tag matches a tag exactly, ignoring case. An empty tag matches all.
func (s *Store) List(query, tag string) []model.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	q := strings.ToLower(strings.TrimSpace(query))
	tag = strings.ToLower(strings.TrimSpace(tag))
	out := make([]model.Note, 0, len(s.notes))
	for _, n := range s.notes {
		if q != "" && !strings.Contains(strings.ToLower(n.Title+"\n"+n.Body+"\n"+strings.Join(n.Tags, " ")), q) {
			continue
		}
		if tag != "" && !hasTag(n, tag) {
			continue
		}
		out = append(out, n)
	}
	return out
}

func hasTag(n model.Note, tag string) bool {
	for _, t := range n.Tags {
		if strings.ToLower(t) == tag {
			return true
		}
	}
	return false
}

// Get returns the note with id.
func (s *Store) Get(id int) (model.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, n := range s.notes {
		if n.ID == id {
			return n, true
		}
	}
	return model.Note{}, false
}

// Add stores a note at the top of the library and returns it.
func (s *Store) Add(title, body string, tags []string) model.Note {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := model.Note{
		ID:      s.next,
		Title:   title,
		Body:    body,
		Tags:    tags,
		Created: time.Now().UTC(),
	}
	s.next++
	s.notes = append([]model.Note{n}, s.notes...)
	return n
}

// MarkRead marks the note read and returns it.
func (s *Store) MarkRead(id int) (model.Note, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, n := range s.notes {
		if n.ID == id {
			s.notes[i].Read = true
			return s.notes[i], true
		}
	}
	return model.Note{}, false
}

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

type librarySnapshot struct {
	Next  int          `json:"next"`
	Notes []model.Note `json:"notes"`
}

// Snapshot encodes the library so another process can restore it.
func (s *Store) Snapshot() ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	notes := make([]model.Note, len(s.notes))
	copy(notes, s.notes)
	return json.Marshal(librarySnapshot{Next: s.next, Notes: notes})
}

// Restore replaces the library with a snapshot. A bad snapshot leaves the store unchanged.
func (s *Store) Restore(data []byte) error {
	var snap librarySnapshot
	if err := json.Unmarshal(data, &snap); err != nil {
		return err
	}
	if snap.Next < 1 || len(snap.Notes) == 0 {
		return fmt.Errorf("empty library")
	}
	for _, n := range snap.Notes {
		if n.ID >= snap.Next {
			return fmt.Errorf("note %d is not below next id %d", n.ID, snap.Next)
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.next = snap.Next
	s.notes = snap.Notes
	return nil
}
