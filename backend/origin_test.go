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

func TestProductionOrigin(t *testing.T) {
	const site = "https://calm-flower-0fce4c30f.8.azurestaticapps.net"
	r := httptest.NewRequest("GET", "https://jcp-truco-online-api-avbuddd0cdayb2ba.westus2-01.azurewebsites.net/ws", nil)
	for _, value := range []string{site, site + "/", " " + site + "/ "} {
		t.Setenv("VIRA_FRONTEND_ORIGIN", value)
		r.Header.Set("Origin", site)
		if !allowedOrigin(r) {
			t.Fatal("production origin rejected")
		}
		r.Header.Set("Origin", site+".example.com")
		if allowedOrigin(r) {
			t.Fatal("unrelated origin accepted")
		}
	}
}
