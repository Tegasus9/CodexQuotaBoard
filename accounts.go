package main

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// The CLI default is a moving source, never an alias. Keep its identity after
// a switch, but only show quotas from a live login in the current refresh.
type savedAccount struct {
	Ref         string
	Key         string
	Email       string
	DisplayName string `json:",omitempty"`
	Aliases     []string
	WasDefault  bool
	Hidden      bool
}

type accountBook []*savedAccount

const bookFile = ".monitor-accounts.json"

func readBook(root string) (accountBook, error) {
	data, err := os.ReadFile(filepath.Join(root, bookFile))
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var book accountBook
	if err := json.Unmarshal(data, &book); err != nil {
		return nil, err
	}
	for _, a := range book {
		if a == nil || a.Key == "" || !validRef(a.Ref) {
			return nil, os.ErrInvalid
		}
	}
	return book, nil
}

func (book accountBook) save(root string) error {
	data, err := json.Marshal(book)
	if err != nil {
		return err
	}
	path := filepath.Join(root, bookFile)
	if old, err := os.ReadFile(path); bytes.Equal(old, data) || (os.IsNotExist(err) && len(book) == 0) {
		return nil
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(root, ".accounts-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.Write(data)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

// A random local handle identifies a row across refreshes and open tabs.
// It cannot be used as a profile name or reverse-mapped to an email.
func validRef(ref string) bool {
	if len(ref) != 33 || ref[0] != '@' {
		return false
	}
	_, err := hex.DecodeString(ref[1:])
	return err == nil
}

func (book accountBook) alias(name string) *savedAccount {
	for _, a := range book {
		if a.hasAlias(name) {
			return a
		}
	}
	return nil
}

func (a *savedAccount) hasAlias(name string) bool {
	return slices.ContainsFunc(a.Aliases, func(alias string) bool { return strings.EqualFold(alias, name) })
}

func (book accountBook) nameTaken(name string, except *savedAccount) bool {
	for _, a := range book {
		if a == except {
			continue
		}
		if strings.EqualFold(a.DisplayName, name) || a.hasAlias(name) {
			return true
		}
	}
	return false
}

func (book accountBook) setHidden(root, ref string, hidden bool) error {
	for _, a := range book {
		if a.Ref == ref {
			a.Hidden = hidden
			return book.save(root)
		}
	}
	return os.ErrNotExist
}

func (book accountBook) forgetAlias(root, name string) error {
	for _, a := range book {
		a.Aliases = slices.DeleteFunc(a.Aliases, func(n string) bool { return strings.EqualFold(name, n) })
	}
	return book.save(root)
}

func (book *accountBook) reconcile(s *snapshot) {
	known := make(map[string]*savedAccount)
	for _, a := range *book {
		known[a.Key] = a
	}
	// Keep a saved alias associated during network errors. Never guess the
	// default identity from its prior value, a masked email or quota numbers.
	sources := make(map[string]balance)
	var unknown []balance
	for _, b := range s.Accounts {
		if b.key == "" && b.Name != "" && (b.Error == "failed" || b.Error == "timeout" || b.Error == "login") {
			if a := book.alias(b.Name); a != nil {
				b.key = a.Key
			}
		}
		if b.key == "" {
			unknown = append(unknown, b)
			continue
		}
		a := known[b.key]
		if a == nil {
			var id [16]byte
			rand.Read(id[:])
			a = &savedAccount{Key: b.key, Ref: "@" + hex.EncodeToString(id[:]), Email: b.Email}
			known[b.key] = a
			*book = append(*book, a)
		}
		if b.Name == "" {
			a.WasDefault = true
		} else if !slices.Contains(a.Aliases, b.Name) {
			// An explicit new independent sign-in also restores this identity.
			a.Aliases = append(a.Aliases, b.Name)
			a.Hidden = false
		}
		sources[b.Name] = b
	}

	s.Accounts = nil
	kept := (*book)[:0]
	for _, a := range *book {
		a.Aliases = slices.DeleteFunc(a.Aliases, func(name string) bool { return sources[name].key != a.Key })
		if !a.WasDefault && len(a.Aliases) == 0 {
			continue
		}
		kept = append(kept, a)
		current := sources[""].key == a.Key
		row := balance{Email: a.Email, Error: "previous"}
		// Prefer a working independent login while retaining the original
		// display alias even if a second source supplies a better reading.
		for i, name := range a.Aliases {
			if i == 0 || row.Error != "" && sources[name].Error == "" {
				row = sources[name]
			}
		}
		if current && (len(a.Aliases) == 0 || row.Error != "" && sources[""].Error == "") {
			row = sources[""]
		}
		if len(a.Aliases) > 0 {
			row.Name = a.Aliases[0]
		}
		row.Email, row.Ref, row.Current = a.Email, a.Ref, current
		row.DisplayName = a.DisplayName
		if a.Hidden {
			s.Hidden = append(s.Hidden, balance{Name: row.Name, Ref: a.Ref, Email: a.Email, DisplayName: a.DisplayName})
		} else {
			s.Accounts = append(s.Accounts, row)
		}
	}
	*book = kept
	for _, b := range unknown {
		if b.Name == "" && b.Error == "login" && (len(s.Accounts) != 0 || len(unknown) > 1) {
			continue
		}
		s.Accounts = append(s.Accounts, b)
	}
}
