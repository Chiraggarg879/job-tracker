package main

import (
	"path/filepath"
	"testing"
	"time"
)

func TestStoreDue(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	s, err := LoadStore(path)
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	if !s.Due("Remotive", 6, start) {
		t.Error("first fetch should be due")
	}
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	// Each GitHub run is a new process, so the limit must survive a reload.
	if s, err = LoadStore(path); err != nil {
		t.Fatal(err)
	}
	if s.Due("Remotive", 6, start.Add(5*time.Hour)) {
		t.Error("should not be due after 5 hours")
	}
	if !s.Due("Remotive", 6, start.Add(6*time.Hour)) {
		t.Error("should be due after 6 hours")
	}
	if s.Due("Remotive", 6, start.Add(7*time.Hour)) {
		t.Error("the second fetch should restart the wait")
	}
	if !s.Due("Stripe", 0, start) || !s.Due("Stripe", 0, start) {
		t.Error("a source without a limit should always be due")
	}
}
