package main

import (
	"os"
	"testing"
)

func TestSaveLoadTokenRoundTrip(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if tokenFileExists() {
		t.Fatal("expected no token file in fresh temp home")
	}

	if err := saveToken("ghp_example123", "correct-password"); err != nil {
		t.Fatalf("saveToken: %v", err)
	}

	if !tokenFileExists() {
		t.Fatal("expected token file to exist after saving")
	}

	got, err := loadToken("correct-password")
	if err != nil {
		t.Fatalf("loadToken with correct password: %v", err)
	}
	if got != "ghp_example123" {
		t.Fatalf("got %q, want %q", got, "ghp_example123")
	}

	if _, err := loadToken("wrong-password"); err == nil {
		t.Fatal("expected error loading with wrong password")
	}
}

func TestTokenFilePermissions(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if err := saveToken("secret", "pw"); err != nil {
		t.Fatalf("saveToken: %v", err)
	}
	path, err := tokenFilePath()
	if err != nil {
		t.Fatalf("tokenFilePath: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat: %v", err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("got perm %o, want 0600", info.Mode().Perm())
	}
}

func TestLoadTokenMissingFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	if _, err := loadToken("anything"); err == nil {
		t.Fatal("expected error loading a token that was never saved")
	}
}
