package docker

import (
	"os"
	"testing"
)

// Integration test against the local Docker engine. Point ARTP_TEST_IMAGE_TAR
// at the output of `docker save <small image>`; loading it again is harmless.
func TestLoadIntegration(t *testing.T) {
	path := os.Getenv("ARTP_TEST_IMAGE_TAR")
	if path == "" {
		t.Skip("ARTP_TEST_IMAGE_TAR not set")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := Load(data); err != nil {
		t.Fatal(err)
	}
	if err := Load([]byte("not a tar")); err == nil {
		t.Fatal("expected an error for invalid data")
	}
}
