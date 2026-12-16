package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io"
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
func dashboard(host string, load func() snapshot, add func(context.Context, string) error) http.Handler {
	var mu sync.Mutex
	var active *refresh
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "web/index.html")
	})
	mux.Handle("GET /web/", http.FileServerFS(assets))
	mux.HandleFunc("POST /api/accounts", func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Name string }
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		if err != nil || json.Unmarshal(body, &request) != nil || !validName(request.Name) {
			http.Error(w, "invalidName", http.StatusBadRequest)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		err = add(ctx, request.Name)
		switch {
		case err == nil:
			// A refresh started before login may still have the old account list.
			mu.Lock()
			active = nil
			mu.Unlock()
			w.WriteHeader(http.StatusCreated)
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			http.Error(w, "loginTimeout", http.StatusGatewayTimeout)
		case errors.Is(err, errDuplicate):
			http.Error(w, "duplicate", http.StatusConflict)
		case errors.Is(err, errLoginBusy):
			http.Error(w, "busy", http.StatusConflict)
		case errors.Is(err, errMissingCLI):
			http.Error(w, "missingCLI", http.StatusServiceUnavailable)
		default:
			http.Error(w, "loginFailed", http.StatusBadGateway)
		}
	})
	mux.HandleFunc("POST /api/refresh", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		if active == nil {
			active = &refresh{done: make(chan struct{})}
			go func(job *refresh) {
				job.result = load()
				mu.Lock()
				if active == job {
					active = nil
				}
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
		if r.Host != host || (r.Method == http.MethodPost && r.Header.Get("Origin") != "http://"+host) {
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
