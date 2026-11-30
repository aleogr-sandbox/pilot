package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func get(t *testing.T, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	newMux().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

func expect(t *testing.T, rec *httptest.ResponseRecorder, body string) {
	t.Helper()
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if got := rec.Header().Get("Content-Type"); got != "text/plain; charset=utf-8" {
		t.Errorf("Content-Type = %q, want text/plain", got)
	}
	if got := rec.Body.String(); got != body {
		t.Errorf("body = %q, want %q", got, body)
	}
}

func TestRoot(t *testing.T) {
	expect(t, get(t, "/"), "status: ok\n")
}

func TestRootTenant(t *testing.T) {
	tests := []struct {
		host string
		body string
	}{
		{"acme.pilot-dev.aleogr.dev", "status: ok (tenant: acme)\n"},
		{"pilot-dev.aleogr.dev", "status: ok\n"},
		{"pilot-status-abc123-uc.a.run.app", "status: ok\n"},
		{"acme.pilot-dev.aleogr.dev:443", "status: ok (tenant: acme)\n"},
		{"Acme.Pilot-Dev.aleogr.dev", "status: ok (tenant: acme)\n"},
		{"my-tenant.pilot-dev.aleogr.dev", "status: ok\n"},
		{"acme.other-dev.aleogr.dev", "status: ok\n"},
	}
	for _, tt := range tests {
		t.Run(tt.host, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Host = tt.host
			rec := httptest.NewRecorder()
			newMux().ServeHTTP(rec, req)
			expect(t, rec, tt.body)
		})
	}
}

func TestHealthz(t *testing.T) {
	expect(t, get(t, "/healthz"), "ok\n")
}
