package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSetHeadersDefault(t *testing.T) {
	t.Setenv(CORSAllowedOriginsEnv, "")
	req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
	req.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	SetHeaders(w, req)

	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Fatalf("expected wildcard origin, got %q", got)
	}
	if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
		t.Fatalf("expected no credentials with wildcard origin, got %q", got)
	}
}

func TestSetHeadersAllowlist(t *testing.T) {
	t.Setenv(CORSAllowedOriginsEnv, "https://app.example.com, https://admin.example.com")

	t.Run("allowed origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		req.Header.Set("Origin", "https://app.example.com")
		w := httptest.NewRecorder()
		SetHeaders(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://app.example.com" {
			t.Fatalf("expected reflected origin, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
			t.Fatalf("expected credentials for allowed origin, got %q", got)
		}
		if got := w.Header().Get("Vary"); got != "Origin" {
			t.Fatalf("expected Vary: Origin, got %q", got)
		}
	})

	t.Run("denied origin", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		req.Header.Set("Origin", "https://evil.example")
		w := httptest.NewRecorder()
		SetHeaders(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
			t.Fatalf("expected no allow-origin header, got %q", got)
		}
		if got := w.Header().Get("Access-Control-Allow-Credentials"); got != "" {
			t.Fatalf("expected no credentials header, got %q", got)
		}
	})

	t.Run("wildcard entry", func(t *testing.T) {
		t.Setenv(CORSAllowedOriginsEnv, "*")
		req := httptest.NewRequest(http.MethodGet, "http://example.com/", nil)
		req.Header.Set("Origin", "https://any.example")
		w := httptest.NewRecorder()
		SetHeaders(w, req)

		if got := w.Header().Get("Access-Control-Allow-Origin"); got != "https://any.example" {
			t.Fatalf("expected reflected origin, got %q", got)
		}
	})
}
