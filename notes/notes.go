// Package notes stores the library in an embedded PocketBase app.
// The PocketBase HTTP server is not started. Laravel serves the pages and
// calls this store directly, so the SQLite file is the database and the
// admin API stays closed.
package notes

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const collection = "notes"

// Note is one library record.
type Note struct {
	ID      string
	Title   string
	Body    string
	Tags    []string
	Created time.Time
	Read    bool
}

// Store is a PocketBase application used as a database.
type Store struct {
	mu  sync.Mutex
	app *pocketbase.PocketBase
}

// Open bootstraps PocketBase in dir, creates the notes collection, and seeds it once.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	// PocketBase reads os.Args while it is constructed. Tests and `go run`
	// pass flags that are not its own, so hide them for this call.
	saved := os.Args
	os.Args = []string{saved[0]}
	pb := pocketbase.NewWithConfig(pocketbase.Config{
		DefaultDataDir:  dir,
		HideStartBanner: true,
	})
	os.Args = saved

	if err := pb.Bootstrap(); err != nil {
		return nil, fmt.Errorf("pocketbase: %w", err)
	}
	store := &Store{app: pb}
	if err := store.ensure(); err != nil {
		_ = pb.ClearBootstrap()
		return nil, err
	}
	return store, nil
}

// Close releases the database files.
func (s *Store) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.app == nil {
		return nil
	}
	err := s.app.ClearBootstrap()
	s.app = nil
	return err
}

func (s *Store) ensure() error {
	if _, err := s.app.FindCollectionByNameOrId(collection); err != nil {
		col := core.NewBaseCollection(collection)
		col.Fields.Add(
			&core.TextField{Name: "title", Required: true, Max: 200},
			&core.TextField{Name: "body", Required: true, Max: 20000},
			&core.TextField{Name: "tags", Max: 160},
			&core.TextField{Name: "written", Required: true, Max: 40},
			&core.BoolField{Name: "read"},
		)
		if err := s.app.Save(col); err != nil {
			return fmt.Errorf("notes collection: %w", err)
		}
	}
	existing, err := s.app.FindAllRecords(collection)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	for _, n := range seedNotes() {
		if _, err := s.insert(n.Title, n.Body, n.Tags, n.Created, n.Read); err != nil {
			return err
		}
	}
	return nil
}

func seedNotes() []Note {
	return []Note{
		{
			Title:   "HTML first",
			Tags:    []string{"html"},
			Created: date(2026, 12, 12),
			Body: "The page is a form and a list. Submitting the form stores a note and returns the list. Filtering is a GET with a query string. Both work if the script never loads.\n\n" +
				"HTMX replaces the list or the read state in place. The response is HTML, not a JSON payload the client has to interpret. When that is enough, there is no reason to add a second representation.",
		},
		{
			Title:   "Measure and silence",
			Tags:    []string{"reading"},
			Created: date(2026, 12, 9),
			Body: "Long text wants a measure around sixty-five characters. Wider than that, the eye loses the start of the next line. Narrower, the rhythm breaks too often.\n\n" +
				"Whitespace is doing structural work. It groups a title with its paragraph and separates one note from the next. A line between them would only repeat what the space already said.",
		},
		{
			Title:   "Type does the work",
			Tags:    []string{"type"},
			Created: date(2026, 12, 5),
			Read:    true,
			Body: "Geist carries the interface: navigation, lists, forms, and metadata. Instrument Serif is reserved for reading, where a longer line and a softer rhythm help.\n\n" +
				"Weight marks the current place. A list title is medium when it is unread and regular when it has been read. Color stays near black and near white. Muted text is for metadata, not for hiding something a person needs.",
		},
		{
			Title:   "Every element earns its place",
			Tags:    []string{"design"},
			Created: date(2026, 12, 2),
			Read:    true,
			Body: "A screen is finished when nothing else can be removed. The test is practical: if the task still makes sense without the element, the element was decoration.\n\n" +
				"Borders, shadows, and icons tend to arrive in sets. One is added to match another, and the page gets louder without getting clearer. Hierarchy can come from size, weight, and the space between things.\n\n" +
				"This library keeps a single accent, and uses it for the action that matters. Everything else is text on a quiet ground.",
		},
	}
}

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// List returns notes that match query and tag, newest first.
// query matches title, body, or tags, ignoring case. tag matches one tag exactly.
func (s *Store) List(query, tag string) ([]Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	records, err := s.app.FindAllRecords(collection)
	if err != nil {
		return nil, err
	}
	q := strings.ToLower(strings.TrimSpace(query))
	tag = strings.ToLower(strings.TrimSpace(tag))
	out := make([]Note, 0, len(records))
	for _, rec := range records {
		n := fromRecord(rec)
		if q != "" && !strings.Contains(strings.ToLower(n.Title+"\n"+n.Body+"\n"+strings.Join(n.Tags, " ")), q) {
			continue
		}
		if tag != "" && !hasTag(n, tag) {
			continue
		}
		out = append(out, n)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Created.Equal(out[j].Created) {
			return out[i].ID > out[j].ID
		}
		return out[i].Created.After(out[j].Created)
	})
	return out, nil
}

// Get returns the note with id.
func (s *Store) Get(id string) (Note, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, err := s.app.FindRecordById(collection, id)
	if err != nil {
		return Note{}, false, nil
	}
	return fromRecord(rec), true, nil
}

// Add stores a note at the current time and returns it.
func (s *Store) Add(title, body string, tags []string) (Note, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.insert(title, body, tags, time.Now().UTC(), false)
}

// MarkRead marks the note read and returns it.
func (s *Store) MarkRead(id string) (Note, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, err := s.app.FindRecordById(collection, id)
	if err != nil {
		return Note{}, false, nil
	}
	rec.Set("read", true)
	if err := s.app.Save(rec); err != nil {
		return Note{}, false, err
	}
	return fromRecord(rec), true, nil
}

func (s *Store) insert(title, body string, tags []string, created time.Time, read bool) (Note, error) {
	col, err := s.app.FindCollectionByNameOrId(collection)
	if err != nil {
		return Note{}, err
	}
	rec := core.NewRecord(col)
	rec.Set("title", title)
	rec.Set("body", body)
	rec.Set("tags", strings.Join(tags, " "))
	rec.Set("written", created.UTC().Format(time.RFC3339))
	rec.Set("read", read)
	if err := s.app.Save(rec); err != nil {
		return Note{}, err
	}
	return fromRecord(rec), nil
}

func fromRecord(rec *core.Record) Note {
	created, err := time.Parse(time.RFC3339, rec.GetString("written"))
	if err != nil {
		created = rec.GetDateTime("created").Time()
	}
	return Note{
		ID:      rec.Id,
		Title:   rec.GetString("title"),
		Body:    rec.GetString("body"),
		Tags:    splitTags(rec.GetString("tags")),
		Created: created,
		Read:    rec.GetBool("read"),
	}
}

func splitTags(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	return strings.Fields(s)
}

func hasTag(n Note, tag string) bool {
	for _, t := range n.Tags {
		if strings.ToLower(t) == tag {
			return true
		}
	}
	return false
}
