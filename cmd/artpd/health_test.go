package main

import (
	"path/filepath"
	"testing"
)

func TestHealthMarker(t *testing.T) {
	path := filepath.Join(t.TempDir(), "healthy")

	if err := checkHealth(path); err == nil {
		t.Fatal("expected unhealthy before the marker exists")
	}
	if err := setHealthy(path, true); err != nil {
		t.Fatal(err)
	}
	if err := checkHealth(path); err != nil {
		t.Fatalf("expected healthy, got %v", err)
	}
	if err := setHealthy(path, false); err != nil {
		t.Fatal(err)
	}
	if err := checkHealth(path); err == nil {
		t.Fatal("expected unhealthy after clearing")
	}
	if err := setHealthy(path, false); err != nil {
		t.Fatalf("clearing twice should not fail: %v", err)
	}
}
