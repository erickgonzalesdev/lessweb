package notes

import (
	"errors"
	"strings"
	"unicode/utf8"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
)

const usersCollection = "users"

var (
	// ErrAccountEmail means the address cannot be stored.
	ErrAccountEmail = errors.New("notes: email is not usable")
	// ErrAccountPassword means the password is outside 8 to 72 characters.
	ErrAccountPassword = errors.New("notes: password must be 8 to 72 characters")
	// ErrAccountExists means that email already has an account.
	ErrAccountExists = errors.New("notes: account already exists")
	// ErrAccountName means the name is too long.
	ErrAccountName = errors.New("notes: name is too long")
)

// User is one PocketBase auth record. The session stores the ID.
type User struct {
	ID    string
	Email string
	Name  string
}

func (s *Store) ensureUsers() error {
	if _, err := s.app.FindCollectionByNameOrId(usersCollection); err == nil {
		return nil
	}
	users := core.NewAuthCollection(usersCollection)
	users.Fields.Add(&core.TextField{Name: "name", Max: 255})
	if err := s.app.Save(users); err != nil {
		return err
	}
	return nil
}

// Register creates an account and returns it. The password is stored hashed.
// Verification mail is not sent; this process has no mailer.
func (s *Store) Register(email, password, name string) (User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	name = strings.TrimSpace(name)
	switch {
	case !validEmail(email):
		return User{}, ErrAccountEmail
	case len(password) < 8 || len(password) > 72:
		return User{}, ErrAccountPassword
	case utf8.RuneCountInString(name) > 80:
		return User{}, ErrAccountName
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	if _, err := s.app.FindAuthRecordByEmail(usersCollection, email); err == nil {
		return User{}, ErrAccountExists
	}
	col, err := s.app.FindCollectionByNameOrId(usersCollection)
	if err != nil {
		return User{}, err
	}
	rec := core.NewRecord(col)
	rec.SetEmail(email)
	rec.SetPassword(password)
	rec.SetVerified(true)
	rec.Set("name", name)
	if err := s.app.Save(rec); err != nil {
		return User{}, err
	}
	return userFrom(rec), nil
}

// Authenticate returns the account when email and password match.
func (s *Store) Authenticate(email, password string) (User, bool, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, err := s.app.FindAuthRecordByEmail(usersCollection, email)
	if err != nil || !rec.ValidatePassword(password) {
		return User{}, false, nil
	}
	return userFrom(rec), true, nil
}

// FindUser returns the account with id.
func (s *Store) FindUser(id string) (User, bool, error) {
	if id == "" {
		return User{}, false, nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, err := s.app.FindRecordById(usersCollection, id)
	if err != nil {
		return User{}, false, nil
	}
	return userFrom(rec), true, nil
}

func userFrom(rec *core.Record) User {
	return User{ID: rec.Id, Email: rec.Email(), Name: rec.GetString("name")}
}

func validEmail(s string) bool {
	if s == "" || len(s) > 255 || strings.ContainsAny(s, " \t\r\n") {
		return false
	}
	at := strings.LastIndex(s, "@")
	if at < 1 || at >= len(s)-1 {
		return false
	}
	domain := s[at+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}
