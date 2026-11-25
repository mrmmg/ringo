package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStoreRoundTripAndGuards(t *testing.T) {
	d := t.TempDir()
	s := NewStoreService(d)
	if got, _ := s.Load("contacts"); got != "[]" {
		t.Fatalf("empty store = %q", got)
	}
	if err := s.Save("contacts", `[{"id":"1","name":"Ali"}]`); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Load("contacts"); got != `[{"id":"1","name":"Ali"}]` {
		t.Fatalf("got %q", got)
	}
	for _, bad := range []string{`{"a":1}`, `not json`, `"str"`} {
		if s.Save("contacts", bad) == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	if s.Save("../evil", `[]`) == nil || func() bool { _, e := s.Load("../evil"); return e == nil }() {
		t.Fatal("path traversal accepted")
	}
}

func TestStoreCorruptFileFallsBack(t *testing.T) {
	d := t.TempDir()
	s := NewStoreService(d)
	_ = os.WriteFile(filepath.Join(d, "data", "history.json"), []byte("{broken"), 0o600)
	if got, err := s.Load("history"); err != nil || got != "[]" {
		t.Fatalf("%q %v", got, err)
	}
}
