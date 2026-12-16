package main

import (
	"net/http/httptest"
	"testing"
)

func TestAllowedOrigin(t *testing.T) {
	r := httptest.NewRequest("GET", "http://localhost:20510/ws", nil)
	t.Setenv("VIRA_FRONTEND_ORIGIN", "")
	r.Header.Set("Origin", "http://localhost:20510")
	if !allowedOrigin(r) {
		t.Fatal("local proxy")
	}
	t.Setenv("VIRA_FRONTEND_ORIGIN", "https://example.org")
	r.Header.Set("Origin", "https://example.org.evil.test")
	if allowedOrigin(r) {
		t.Fatal("foreign origin")
	}
	r.Header.Set("Origin", "https://example.org")
	if !allowedOrigin(r) {
		t.Fatal("configured origin")
	}
}
