package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNewHandler(t *testing.T) {
	h := newHandler("<script>alert(1)</script> hi")

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if ct := rec.Header().Get("Content-Type"); ct != "text/html; charset=utf-8" {
		t.Fatalf("Content-Type = %q, want %q", ct, "text/html; charset=utf-8")
	}
	body := rec.Body.String()
	if strings.Contains(body, "<script>") {
		t.Fatalf("response did not escape HTML: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;alert(1)&lt;/script&gt; hi") {
		t.Fatalf("response missing escaped message: %s", body)
	}

	miss := httptest.NewRequest(http.MethodGet, "/other", nil)
	missRec := httptest.NewRecorder()
	h.ServeHTTP(missRec, miss)
	if missRec.Code != http.StatusNotFound {
		t.Fatalf("GET /other status = %d, want %d", missRec.Code, http.StatusNotFound)
	}
}
