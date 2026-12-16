package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRemoveAndRestoreByAlias(t *testing.T) {
	root := t.TempDir()
	m := loginManager{root: root}
	for _, name := range []string{"Original", "Copy"} {
		home := filepath.Join(root, name)
		if err := os.Mkdir(home, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, readyFile), nil, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(home, "keep.txt"), []byte("unchanged"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"Copy", "Copy", ""} {
		if err := m.setMonitored(name, false); err != nil {
			t.Fatal(err)
		}
	}
	accounts, hidden, err := profiles(root)
	if err != nil || len(accounts) != 1 || accounts[0].name != "Original" || len(hidden) != 2 || hidden[0] != "" || hidden[1] != "Copy" {
		t.Fatalf("after removal: %+v, %v, %v", accounts, hidden, err)
	}
	if data, err := os.ReadFile(filepath.Join(root, "Copy", "keep.txt")); err != nil || string(data) != "unchanged" {
		t.Fatal("profile data changed")
	}
	if err := m.setMonitored("Original", false); err != nil {
		t.Fatal(err)
	}
	if accounts, _, err := profiles(root); err != nil || len(accounts) != 0 {
		t.Fatalf("expected empty dashboard: %+v %v", accounts, err)
	}
	for _, name := range []string{"", "Copy", "Copy", "Original"} {
		if err := m.setMonitored(name, true); err != nil {
			t.Fatal(err)
		}
	}
	accounts, hidden, err = profiles(root)
	if err != nil || len(accounts) != 3 || len(hidden) != 0 {
		t.Fatalf("after restore: %+v %v %v", accounts, hidden, err)
	}
	if err := m.setMonitored("Unknown", true); err == nil {
		t.Fatal("restored an unknown account")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if err := m.setMonitored("Copy", false); err != errLoginBusy {
		t.Fatal("changed account during sign-in")
	}
}
