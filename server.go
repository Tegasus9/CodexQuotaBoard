package main

import (
	"context"
	"embed"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"sync"
	"time"
)

//go:embed web
var assets embed.FS

type snapshot struct {
	Accounts  []balance `json:"accounts"`
	Hidden    []balance `json:"hidden,omitempty"`
	CheckedAt time.Time `json:"checkedAt"`
	Error     string    `json:"error,omitempty"`
}

func (m *loginManager) collect(ctx context.Context) snapshot {
	cli := findCLI()
	if cli == "" {
		return snapshot{Error: "missingCLI"}
	}
	for {
		m.state.Lock()
		revision := m.revision
		accounts, hidden, err := profiles(m.root)
		book, bookErr := readBook(m.root)
		m.state.Unlock()
		if err != nil || bookErr != nil {
			return snapshot{Error: "profiles"}
		}
		result := snapshot{Accounts: query(ctx, cli, accounts, book)}
		for _, name := range hidden {
			result.Hidden = append(result.Hidden, balance{Name: name})
		}
		m.state.Lock()
		// A sign-in or removal may have completed while Codex was running.
		// Do not overwrite it with the old profile list.
		if revision != m.revision {
			m.state.Unlock()
			if ctx.Err() != nil {
				return snapshot{Error: "failed"}
			}
			continue
		}
		book.reconcile(&result)
		if err := book.save(m.root); err != nil {
			result.Error = "profiles"
		}
		// A second tab may already be refreshing after an invalidation.
		// It must reuse any row handles allocated by this refresh.
		m.revision++
		m.state.Unlock()
		result.CheckedAt = time.Now()
		return result
	}
}

func query(ctx context.Context, cli string, accounts []profile, book accountBook) []balance {
	rows := make([]balance, len(accounts))
	slots := make(chan struct{}, 4)
	var wg sync.WaitGroup
	for i, p := range accounts {
		if a := book.alias(p.name); a != nil && a.Hidden {
			rows[i] = balance{Name: p.name, key: a.Key}
			continue
		}
		slots <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-slots }()
			rows[i] = readBalance(ctx, cli, p, book)
		}()
	}
	wg.Wait()
	return rows
}

type refresh struct {
	done   chan struct{}
	result snapshot
}

// Concurrent tabs share an in-flight read. The next click always queries Codex.
func dashboard(host string, load func() snapshot, login func(context.Context, string, func(string) error) error, setMonitored func(string, bool) error, rename func(string, string) error) http.Handler {
	var mu sync.Mutex
	var active *refresh
	invalidate := func() {
		// An in-flight refresh may still be reading the previous account list.
		mu.Lock()
		active = nil
		mu.Unlock()
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFileFS(w, r, assets, "web/index.html")
	})
	mux.Handle("GET /web/", http.FileServerFS(assets))
	mux.HandleFunc("POST /api/accounts/rename", func(w http.ResponseWriter, r *http.Request) {
		var request struct{ Ref, Name string }
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		if err != nil || json.Unmarshal(body, &request) != nil || !validRef(request.Ref) || !validName(request.Name) {
			http.Error(w, "invalidName", http.StatusBadRequest)
			return
		}
		err = rename(request.Ref, request.Name)
		switch {
		case errors.Is(err, errDuplicate):
			http.Error(w, "duplicate", http.StatusConflict)
		case errors.Is(err, errLoginBusy):
			http.Error(w, "busy", http.StatusConflict)
		case errors.Is(err, os.ErrNotExist):
			http.Error(w, "missingAccount", http.StatusNotFound)
		case err != nil:
			http.Error(w, "monitorFailed", http.StatusInternalServerError)
		default:
			invalidate()
			w.WriteHeader(http.StatusNoContent)
		}
	})
	mux.HandleFunc("POST /api/monitoring", func(w http.ResponseWriter, r *http.Request) {
		// Only an explicit empty name selects the default account.
		var request struct {
			Name    *string
			Enabled *bool
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		if err != nil || json.Unmarshal(body, &request) != nil || request.Name == nil || request.Enabled == nil ||
			(*request.Name != "" && !validName(*request.Name) && !validRef(*request.Name)) {
			http.Error(w, "invalidName", http.StatusBadRequest)
			return
		}
		err = setMonitored(*request.Name, *request.Enabled)
		switch {
		case errors.Is(err, errLoginBusy):
			http.Error(w, "busy", http.StatusConflict)
		case err != nil:
			http.Error(w, "monitorFailed", http.StatusInternalServerError)
		default:
			invalidate()
			w.WriteHeader(http.StatusNoContent)
		}
	})
	mux.HandleFunc("POST /api/accounts", func(w http.ResponseWriter, r *http.Request) {
		var request struct {
			Name     string
			Ref      string
			CopyLink bool
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 1024))
		if err != nil || json.Unmarshal(body, &request) != nil ||
			!((request.Ref == "" && validName(request.Name)) || (request.Name == "" && validRef(request.Ref))) {
			http.Error(w, "invalidName", http.StatusBadRequest)
			return
		}
		target := request.Name
		if request.Ref != "" {
			target = request.Ref
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Minute)
		defer cancel()
		// Stream the link only to the requesting tab. Disconnecting cancels
		// the same request and its CLI process, just like ordinary sign-in.
		var sendLink func(string) error
		streaming := false
		if request.CopyLink {
			sendLink = func(link string) error {
				streaming = true
				w.Header().Set("Content-Type", "application/x-ndjson")
				if err := json.NewEncoder(w).Encode(map[string]string{"url": link}); err != nil {
					return err
				}
				return http.NewResponseController(w).Flush()
			}
		}
		err = login(ctx, target, sendLink)
		if streaming {
			status := "loginFailed"
			if err == nil {
				invalidate()
				status = "success"
			} else if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				status = "loginTimeout"
			}
			json.NewEncoder(w).Encode(map[string]string{"status": status})
			return
		}
		switch {
		case err == nil:
			invalidate()
			w.WriteHeader(http.StatusCreated)
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			http.Error(w, "loginTimeout", http.StatusGatewayTimeout)
		case errors.Is(err, errDuplicate):
			http.Error(w, "duplicate", http.StatusConflict)
		case errors.Is(err, errLoginBusy):
			http.Error(w, "busy", http.StatusConflict)
		case errors.Is(err, os.ErrNotExist):
			http.Error(w, "missingAccount", http.StatusNotFound)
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
