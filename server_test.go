package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDashboardRefresh(t *testing.T) {
	const host = "127.0.0.1:12345"
	const local = "http://" + host
	var calls int
	handler := dashboard(host, func() snapshot {
		calls++
		return snapshot{Accounts: []balance{{Name: "Work"}}}
	})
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
