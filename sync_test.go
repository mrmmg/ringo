package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestFetchSendsBearerAndReturnsBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			http.Error(w, "no", 401)
			return
		}
		_, _ = w.Write([]byte("name,mobile\nAli,0912\n"))
	}))
	defer srv.Close()
	got, err := fetchCSV(t.Context(), SyncSource{URL: srv.URL, Auth: "bearer", Secret: "tok"})
	if err != nil || !strings.HasPrefix(got, "name,mobile") {
		t.Fatalf("%q %v", got, err)
	}
	if _, err := fetchCSV(t.Context(), SyncSource{URL: srv.URL, Auth: "bearer", Secret: "bad"}); err == nil {
		t.Fatal("401 must be an error")
	}
}

func TestFetchRejectsBadSchemeAndHugeFiles(t *testing.T) {
	if _, err := fetchCSV(t.Context(), SyncSource{URL: "file:///etc/passwd"}); err == nil {
		t.Fatal("file:// accepted")
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(strings.Repeat("a", maxSyncBytes+10)))
	}))
	defer srv.Close()
	if _, err := fetchCSV(t.Context(), SyncSource{URL: srv.URL}); err == nil {
		t.Fatal("oversized body accepted")
	}
}

func TestFetchDropsAuthOnCrossHostRedirect(t *testing.T) {
	var leaked string
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		leaked = r.Header.Get("Authorization")
		_, _ = w.Write([]byte("name\n"))
	}))
	defer other.Close()
	first := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL, http.StatusFound)
	}))
	defer first.Close()
	if _, err := fetchCSV(t.Context(), SyncSource{URL: first.URL, Auth: "bearer", Secret: "tok"}); err != nil {
		t.Fatal(err)
	}
	if leaked != "" {
		t.Fatalf("credential leaked to another host: %q", leaked)
	}
}
