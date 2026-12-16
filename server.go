package main

import (
	"context"
	"embed"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

//go:embed web
var assets embed.FS

type snapshot struct {
	Accounts  []balance `json:"accounts"`
	CheckedAt time.Time `json:"checkedAt"`
	Error     string    `json:"error,omitempty"`
}

func collect(ctx context.Context, root string) snapshot {
	cli := findCLI()
	if cli == "" {
		return snapshot{Error: "missingCLI"}
	}
	accounts, err := profiles(root)
	result := snapshot{Accounts: make([]balance, len(accounts))}
	if err != nil {
		result.Error = "profiles"
	}

	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, p := range accounts {
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			result.Accounts[i] = readBalance(ctx, cli, p)
		}()
	}
	wg.Wait()
	if len(result.Accounts) > 1 && result.Accounts[0].Error == "login" && result.Accounts[0].Email == "" {
		result.Accounts = result.Accounts[1:]
	}
	result.CheckedAt = time.Now()
	return result
}

type refresh struct {
	done   chan struct{}
	result snapshot
}

// Concurrent tabs share an in-flight read. The next click always queries Codex.
func dashboard(host string, load func() snapshot) http.Handler {
	var mu sync.Mutex
	var active *refresh
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "web/index.html")
	})
	mux.Handle("GET /web/", http.FileServerFS(assets))
	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != "http://"+host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		mu.Lock()
		if active == nil {
			active = &refresh{done: make(chan struct{})}
			go func(job *refresh) {
				job.result = load()
				mu.Lock()
				active = nil
				close(job.done)
				mu.Unlock()
			}(active)
		}
		job := active
		mu.Unlock()

		select {
		case <-r.Context().Done():
			return
		case <-job.done:
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			json.NewEncoder(w).Encode(job.result)
		}
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Host != host {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		mux.ServeHTTP(w, r)
	})
}
