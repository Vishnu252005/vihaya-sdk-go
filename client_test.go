package vihaya

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewClient_RequiresAPIKey(t *testing.T) {
	_, err := NewClient("")
	if err == nil {
		t.Fatalf("expected error for empty api key, got nil")
	}
	if !strings.Contains(err.Error(), "api key") {
		t.Errorf("expected error message about api key, got: %v", err)
	}
}

func TestNewClient_Defaults(t *testing.T) {
	c, err := NewClient("vh_test_key")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != DefaultBaseURL {
		t.Errorf("baseURL = %q, want %q", c.baseURL, DefaultBaseURL)
	}
	if c.Events == nil {
		t.Error("Events service should be initialized")
	}
	if c.Payments == nil {
		t.Error("Payments service should be initialized")
	}
	if !strings.HasPrefix(c.userAgent, "vihaya-go/") {
		t.Errorf("userAgent = %q, should start with vihaya-go/", c.userAgent)
	}
}

func TestWithBaseURL_TrimsTrailingSlash(t *testing.T) {
	c, err := NewClient("vh_test_key", WithBaseURL("https://events.vihaya.app/"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.baseURL != "https://events.vihaya.app" {
		t.Errorf("baseURL = %q, want trailing slash stripped", c.baseURL)
	}
}

func TestWithHeader_IsSentOnRequest(t *testing.T) {
	var gotHeader string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotHeader = r.Header.Get("X-Trace-Id")
		_, _ = w.Write([]byte(`{"success":true,"data":[]}`))
	}))
	defer srv.Close()

	c, err := NewClient("vh_test_key",
		WithBaseURL(srv.URL),
		WithHeader("X-Trace-Id", "trace-123"),
	)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if _, err := c.Events.List(context.Background()); err != nil {
		t.Fatalf("list: %v", err)
	}

	if gotHeader != "trace-123" {
		t.Errorf("X-Trace-Id = %q, want %q", gotHeader, "trace-123")
	}
}

func TestAPIKey_SentAsHeader(t *testing.T) {
	var gotKey string
	var gotUA string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotKey = r.Header.Get("x-api-key")
		gotUA = r.Header.Get("User-Agent")
		_, _ = w.Write([]byte(`{"success":true,"data":[]}`))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_secret_key", WithBaseURL(srv.URL))
	_, _ = c.Events.List(context.Background())

	if gotKey != "vh_secret_key" {
		t.Errorf("x-api-key header = %q, want %q", gotKey, "vh_secret_key")
	}
	if !strings.HasPrefix(gotUA, "vihaya-go/") {
		t.Errorf("User-Agent = %q, want prefix vihaya-go/", gotUA)
	}
}

func TestAPIError_404IsParsed(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_, _ = w.Write([]byte(`{"error":"Event not found"}`))
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test_key", WithBaseURL(srv.URL))
	_, err := c.Events.Get(context.Background(), "missing")
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var apiErr *Error
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected *vihaya.Error, got %T", err)
	}
	if apiErr.Status != 404 {
		t.Errorf("status = %d, want 404", apiErr.Status)
	}
	if apiErr.Message != "Event not found" {
		t.Errorf("message = %q, want %q", apiErr.Message, "Event not found")
	}
}

func TestContextCancellation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Drain the request so the client can finish writing before we cancel.
		_, _ = io.Copy(io.Discard, r.Body)
		<-r.Context().Done()
	}))
	defer srv.Close()

	c, _ := NewClient("vh_test_key", WithBaseURL(srv.URL))
	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	_, err := c.Events.List(ctx)
	if err == nil {
		t.Fatal("expected error from cancelled context")
	}
}
