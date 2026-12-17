package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func TestDashboardRefresh(t *testing.T) {
	const host = "127.0.0.1:12345"
	const local = "http://" + host
	var calls int
	handler := dashboard(host, func() snapshot {
		calls++
		return snapshot{Accounts: []balance{{Name: "Work"}}}
	}, nil, nil, nil)
	for _, tc := range []struct {
		method, base, origin string
		want                 int
	}{
		{"GET", local, local, http.StatusMethodNotAllowed},
		{"POST", local, "", http.StatusForbidden},
		{"POST", local, "https://example.com", http.StatusForbidden},
		{"POST", "http://example.com", local, http.StatusForbidden},
		{"POST", local, local, http.StatusOK},
		{"POST", local, local, http.StatusOK},
	} {
		request := httptest.NewRequest(tc.method, tc.base+"/api/refresh", nil)
		request.Header.Set("Origin", tc.origin)
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, request)
		if response.Code != tc.want {
			t.Fatalf("%s %s from %s: got %d, want %d", tc.method, tc.base, tc.origin, response.Code, tc.want)
		}
		if response.Code == http.StatusOK && response.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("quota response could be cached")
		}
	}
	if calls != 2 {
		t.Fatalf("got %d queries, want one per same-origin click", calls)
	}
}

func TestAddAccount(t *testing.T) {
	const origin = "http://127.0.0.1:12345"
	var added []string
	handler := dashboard("127.0.0.1:12345", nil, func(ctx context.Context, name string, sendLink func(string) error) error {
		if sendLink != nil {
			t.Fatal("normal sign-in requested a link")
		}
		added = append(added, name)
		if name == "Work" {
			return errDuplicate
		}
		return nil
	}, nil, nil)
	for _, tc := range []struct {
		origin, body string
		want         int
	}{
		{"https://example.com", `{"name":"Work"}`, 403},
		{"", `{"name":"Work"}`, 403},
		{origin, `{}`, 400},
		{origin, `{"name":"../Other"}`, 400},
		{origin, `{"name":"Work"}`, 409},
		{origin, `{"name":"账号2"}`, 201},
	} {
		req := httptest.NewRequest("POST", origin+"/api/accounts", strings.NewReader(tc.body))
		req.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("%s from %q: got %d, want %d", tc.body, tc.origin, w.Code, tc.want)
		}
	}
	if strings.Join(added, ",") != "Work,账号2" {
		t.Fatalf("unexpected login attempts: %v", added)
	}
}

func TestCopyLoginLink(t *testing.T) {
	const host = "127.0.0.1:12345"
	const origin = "http://" + host
	for _, tc := range []struct {
		origin string
		err    error
		code   int
		want   string
	}{
		{"https://example.org", nil, 403, "Forbidden\n"},
		{origin, nil, 200, "{\"status\":\"success\"}\n"},
		{origin, errLogin, 200, "{\"status\":\"loginFailed\"}\n"},
	} {
		w := httptest.NewRecorder()
		handler := dashboard(host, nil, func(ctx context.Context, name string, send func(string) error) error {
			if tc.code != 200 || name != "Test" || send == nil {
				t.Fatal("unexpected link request")
			}
			if err := send("https://chatgpt.com/example"); err != nil || !w.Flushed {
				t.Fatal("link not delivered before login completion")
			}
			return tc.err
		}, nil, nil)
		req := httptest.NewRequest("POST", origin+"/api/accounts", strings.NewReader(`{"name":"Test","copyLink":true}`))
		req.Header.Set("Origin", tc.origin)
		handler.ServeHTTP(w, req)
		want := tc.want
		if tc.code == 200 {
			if w.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("link could be cached")
			}
			want = `{"url":"https://chatgpt.com/example"}` + "\n" + want
		}
		if w.Code != tc.code || w.Body.String() != want {
			t.Errorf("unexpected response: %d %q", w.Code, w.Body.String())
		}
	}
}

func TestMonitoringRequiresExplicitTargetAndSameOrigin(t *testing.T) {
	const origin = "http://127.0.0.1:12345"
	var calls int
	handler := dashboard("127.0.0.1:12345", nil, nil, func(name string, enabled bool) error {
		calls++
		if name != "Copy" || enabled {
			t.Fatalf("incorrect target: %q %v", name, enabled)
		}
		return nil
	}, nil)
	for _, tc := range []struct {
		origin, body string
		want         int
	}{
		{"https://example.com", `{"name":"Copy","enabled":false}`, 403},
		{origin, `{"name":"Copy"}`, 400},
		{origin, `{"enabled":false}`, 400},
		{origin, `{"name":"../Copy","enabled":false}`, 400},
		{origin, `{"name":"Copy","enabled":false}`, 204},
	} {
		req := httptest.NewRequest("POST", origin+"/api/monitoring", strings.NewReader(tc.body))
		req.Header.Set("Origin", tc.origin)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Errorf("got %d, want %d", w.Code, tc.want)
		}
	}
	if calls != 1 {
		t.Fatalf("got %d updates, expected one", calls)
	}
}

func TestReloginRequiresOneTarget(t *testing.T) {
	const host = "127.0.0.1:12345"
	const origin = "http://" + host
	const ref = "@0123456789abcdef0123456789abcdef"
	calls := 0
	handler := dashboard(host, nil, func(_ context.Context, target string, send func(string) error) error {
		calls++
		if target != ref || send == nil {
			t.Fatal("incorrect sign-in target or mode")
		}
		return os.ErrNotExist
	}, nil, nil)
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"ref":"Work"}`, 400},
		{`{"name":"` + ref + `"}`, 400},
		{`{"ref":"` + ref + `","name":"Other"}`, 400},
		{`{"ref":"` + ref + `","copyLink":true}`, 404},
	} {
		req := httptest.NewRequest("POST", origin+"/api/accounts", strings.NewReader(tc.body))
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("request %s got %d", tc.body, w.Code)
		}
	}
	if calls != 1 {
		t.Fatal(calls)
	}
}
