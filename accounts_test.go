package main

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sample(name, email string) balance {
	remaining := 67.0
	b := balance{Name: name, FiveHour: &remaining}
	b.identify(email, "")
	return b
}

func (book *accountBook) refresh(rows ...balance) snapshot {
	s := snapshot{Accounts: rows}
	book.reconcile(&s)
	return s
}

func TestSwitchRestartAndReconnect(t *testing.T) {
	root := t.TempDir()
	var book accountBook
	a := sample("", "alexandra@example.org")
	b := sample("Work", "alexander@example.org")
	first := book.refresh(a, b)
	if len(first.Accounts) != 2 || !first.Accounts[0].Current || first.Accounts[0].Email != first.Accounts[1].Email {
		t.Fatalf("different accounts with the same masked address: %+v", first)
	}
	if err := book.save(root); err != nil {
		t.Fatal(err)
	}
	var err error
	book, err = readBook(root)
	if err != nil {
		t.Fatal(err)
	}
	switched := book.refresh(sample("", " ALEXANDER@example.org "), b)
	if len(switched.Accounts) != 2 || switched.Accounts[0].Ref != first.Accounts[0].Ref ||
		switched.Accounts[0].Error != "previous" || switched.Accounts[0].FiveHour != nil ||
		switched.Accounts[1].Name != "Work" || !switched.Accounts[1].Current {
		t.Fatalf("after switch: %+v", switched)
	}
	a.Name = "Personal"
	pinned := book.refresh(sample("", "alexander@example.org"), b, a)
	if len(pinned.Accounts) != 2 || pinned.Accounts[0].Name != "Personal" || pinned.Accounts[0].FiveHour == nil {
		t.Fatalf("independent login: %+v", pinned)
	}
	back := book.refresh(sample("", "alexandra@example.org"), b, a)
	if len(back.Accounts) != 2 || !back.Accounts[0].Current || back.Accounts[1].Current || back.Accounts[1].FiveHour == nil {
		t.Fatalf("switched back: %+v", back)
	}
	encoded, _ := json.Marshal(back)
	saved, _ := os.ReadFile(filepath.Join(root, bookFile))
	if strings.Contains(string(encoded), a.key) || strings.Contains(string(saved)+string(encoded), "alexandra@") || strings.Contains(string(saved), "fiveHour") {
		t.Fatal("exposed a fingerprint, unmasked address or persisted a balance")
	}
}

func TestRemovalFollowsIdentityAcrossSwitches(t *testing.T) {
	m := loginManager{root: t.TempDir()}
	var book accountBook
	a := sample("", "a@example.org")
	alias := sample("Home", "a@example.org")
	copy := sample("Other", "a@example.org")
	s := book.refresh(a, alias, copy)
	if len(s.Accounts) != 1 || s.Accounts[0].Name != "Home" {
		t.Fatal(s)
	}
	ref := s.Accounts[0].Ref
	if err := book.save(m.root); err != nil {
		t.Fatal(err)
	}
	if err := m.setMonitored(ref, false); err != nil {
		t.Fatal(err)
	}
	book, _ = readBook(m.root)
	s = book.refresh(sample("", "b@example.org"), alias, copy)
	if len(s.Accounts) != 1 || !s.Accounts[0].Current || len(s.Hidden) != 1 || s.Hidden[0].Ref != ref {
		t.Fatal(s)
	}
	s = book.refresh(a, alias, copy)
	if len(s.Accounts) != 1 || s.Accounts[0].Current || len(s.Hidden) != 1 {
		t.Fatal(s)
	}
	if err := book.save(m.root); err != nil {
		t.Fatal(err)
	}
	if err := m.setMonitored(ref, true); err != nil {
		t.Fatal(err)
	}
	book, _ = readBook(m.root)
	s = book.refresh(a, alias, copy)
	if len(s.Accounts) != 2 || !s.Accounts[0].Current || s.Accounts[0].Name != "Home" || len(s.Hidden) != 0 {
		t.Fatal(s)
	}
}

func TestHiddenDefaultSkipsQuotaRequest(t *testing.T) {
	replies := `{"id":1,"result":{}}
{"id":2,"result":{"account":{"type":"chatgpt","email":"alex@example.com"}}}
`
	var requests strings.Builder
	client := appServer{&requests, bufio.NewScanner(strings.NewReader(replies))}
	key := sample("", "alex@example.com").key
	if err := client.read(&balance{}, accountBook{{Key: key, Hidden: true}}); err != nil || strings.Contains(requests.String(), "rateLimits") {
		t.Fatalf("hidden default queried: %v", err)
	}
}

func TestWorkspaceAndReadFailures(t *testing.T) {
	var book accountBook
	a := sample("", "alex@example.org")
	work := sample("Team", "alex@example.org")
	work.identify("alex@example.org", "Team")
	named := sample("Personal", "alex@example.org")
	s := book.refresh(a, work, named)
	if len(s.Accounts) != 2 {
		t.Fatal(s)
	}
	s = book.refresh(a, work, balance{Name: "Personal", Error: "timeout"}, balance{Name: "Unknown", Error: "login"})
	if len(s.Accounts) != 3 || s.Accounts[0].Name != "Personal" || s.Accounts[0].FiveHour == nil || s.Accounts[2].Error != "login" {
		t.Fatal(s)
	}
	s = book.refresh(balance{Error: "login"}, work, named)
	if len(s.Accounts) != 2 || s.Accounts[0].Current {
		t.Fatal(s)
	}
	s = book.refresh(sample("Personal", "new@example.org"), work)
	if len(s.Accounts) != 3 || s.Accounts[0].Error != "previous" || s.Accounts[2].Name != "Personal" {
		t.Fatal(s)
	}
}
