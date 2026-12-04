package main

import (
	"os"
	"testing"
)

func TestSaveRefusesToOverwrite(t *testing.T) {
	t.Chdir(t.TempDir())

	msg := saveCmd("app.tar", []byte("first"))().(actionDoneMsg)
	if msg.err != nil {
		t.Fatalf("first save failed: %v", msg.err)
	}

	msg = saveCmd("app.tar", []byte("second"))().(actionDoneMsg)
	if msg.err == nil {
		t.Fatal("expected an error when the file already exists")
	}
	got, err := os.ReadFile("app.tar")
	if err != nil || string(got) != "first" {
		t.Fatalf("existing file was changed: %q, %v", got, err)
	}
}
