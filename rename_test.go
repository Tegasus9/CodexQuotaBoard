package main

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenameSurvivesSwitchAndRestore(t *testing.T) {
	m := loginManager{root: t.TempDir()}
	var book accountBook
	personal := sample("", "alexandra@example.org")
	work := sample("Work", "alexander@example.org")
	initial := book.refresh(personal, work)
	if err := book.save(m.root); err != nil {
		t.Fatal(err)
	}
	first, second := initial.Accounts[0].Ref, initial.Accounts[1].Ref
	if err := m.rename(first, "个人"); err != nil {
		t.Fatal(err)
	}
	if err := m.rename(second, "团队_1"); err != nil {
		t.Fatal(err)
	}
	if m.revision != 2 {
		t.Fatal("a stale refresh could overwrite the new names")
	}
	if err := m.setMonitored(second, false); err != nil {
		t.Fatal(err)
	}
	refresh := func() snapshot {
		saved, err := readBook(m.root)
		if err != nil {
			t.Fatal(err)
		}
		return saved.refresh(sample("", "alexander@example.org"), work)
	}
	hidden := refresh()
	if len(hidden.Hidden) != 1 || hidden.Hidden[0].DisplayName != "团队_1" || hidden.Accounts[0].DisplayName != "个人" || hidden.Accounts[0].Error != "previous" {
		t.Fatal(hidden)
	}
	if err := m.setMonitored(second, true); err != nil {
		t.Fatal(err)
	}
	restored := refresh()
	if len(restored.Accounts) != 2 {
		t.Fatal(restored)
	}
	row := restored.Accounts[1]
	if row.DisplayName != "团队_1" || row.Name != "Work" || !row.Current || row.Ref != second || row.FiveHour == nil {
		t.Fatalf("lost alias, identity or balance: %+v", row)
	}
}

func TestRenameConflicts(t *testing.T) {
	m := loginManager{root: t.TempDir()}
	var book accountBook
	initial := book.refresh(sample("Personal", "one@example.org"), sample("Work", "two@example.org"))
	if err := book.save(m.root); err != nil {
		t.Fatal(err)
	}
	first, second := initial.Accounts[0].Ref, initial.Accounts[1].Ref
	if err := m.rename(second, "Team"); err != nil {
		t.Fatal(err)
	}
	if err := m.setMonitored(second, false); err != nil {
		t.Fatal(err)
	}
	legacy := filepath.Join(m.root, "Legacy")
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, hiddenFile), nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"tEAm", "WORK", "Legacy"} {
		if err := m.rename(first, name); !errors.Is(err, errDuplicate) {
			t.Errorf("expected conflict for %s, got %v", name, err)
		}
	}
	if err := m.rename(second, "hidden"); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("renamed a hidden account")
	}
	if err := m.rename(first, "PERSONAL"); err != nil {
		t.Fatal(err)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.rename(first, "Busy"); !errors.Is(err, errLoginBusy) {
		t.Fatal("renamed during login")
	}
}

func TestRenameAPI(t *testing.T) {
	const origin = "http://127.0.0.1:12345"
	const ref = "@0123456789abcdef0123456789abcdef"
	var calls int
	handler := dashboard("127.0.0.1:12345", nil, nil, nil, func(id, name string) error {
		calls++
		if id != ref {
			t.Fatal("wrong account")
		}
		switch name {
		case "Busy":
			return errLoginBusy
		case "Taken":
			return errDuplicate
		case "Gone":
			return os.ErrNotExist
		case "项目-1":
			return nil
		}
		t.Fatalf("unexpected rename %q", name)
		return nil
	})
	for _, tc := range []struct {
		from, id, name string
		code           int
	}{
		{"https://example.com", ref, "项目-1", 403},
		{origin, "", "项目-1", 400},
		{origin, "Work", "项目-1", 400},
		{origin, ref, "", 400},
		{origin, ref, "../other", 400},
		{origin, ref, strings.Repeat("云", 33), 400},
		{origin, ref, "Taken", 409},
		{origin, ref, "Busy", 409},
		{origin, ref, "Gone", 404},
		{origin, ref, "项目-1", 204},
	} {
		body := `{"ref":"` + tc.id + `","name":"` + tc.name + `"}`
		req := httptest.NewRequest(http.MethodPost, origin+"/api/accounts/rename", strings.NewReader(body))
		req.Header.Set("Origin", tc.from)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.code {
			t.Errorf("%s: HTTP %d, want %d", body, w.Code, tc.code)
		}
	}
	if calls != 4 {
		t.Fatal("invalid input reached handler")
	}
}
