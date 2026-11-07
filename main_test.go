package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestProbe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/service" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := probe(u.Host); err != nil {
		t.Fatalf("probe healthy server: %v", err)
	}
}

func TestProbeErrors(t *testing.T) {
	if err := probe("not-an-address"); err == nil {
		t.Fatal("expected an error for an address without a port")
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	u, err := url.Parse(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	if err := probe(u.Host); err == nil {
		t.Fatal("expected an error for a non-200 response")
	}
	srv.Close()

	if err := probe(u.Host); err == nil {
		t.Fatal("expected an error for an unreachable server")
	}
}
