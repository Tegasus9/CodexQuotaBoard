package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAccountRoot(t *testing.T) {
	local := t.TempDir()
	fresh := filepath.Join(local, "CodexQuotaBoard", "accounts")
	legacy := filepath.Join(local, "EasyCodexMonitor", "accounts")
	check := func(want string) {
		t.Helper()
		if got, err := accountRoot(local); err != nil || got != want {
			t.Fatalf("accountRoot returned %q, %v, want %q", got, err, want)
		}
	}
	check(fresh)
	if err := os.MkdirAll(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	check(legacy)
	if _, err := os.Stat(fresh); !os.IsNotExist(err) {
		t.Fatal("created a new home during upgrade")
	}
	if err := os.MkdirAll(fresh, 0700); err != nil {
		t.Fatal(err)
	}
	check(fresh)
}

func TestAccountRootReportsInvalidLegacyPath(t *testing.T) {
	local := t.TempDir()
	legacy := filepath.Join(local, "EasyCodexMonitor")
	if err := os.Mkdir(legacy, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "accounts"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := accountRoot(local); err == nil {
		t.Fatal("unexpected fallback to an empty account list")
	}
}
