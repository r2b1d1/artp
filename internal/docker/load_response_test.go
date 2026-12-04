package docker

import "testing"

func TestCheckLoadResponse(t *testing.T) {
	ok := "{\"stream\":\"Loaded image: a:1\\n\"}\n{\"stream\":\"Loaded image: b:2\\n\"}\n"
	if err := checkLoadResponse([]byte(ok)); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if err := checkLoadResponse(nil); err != nil {
		t.Fatalf("an empty response is not an error: %v", err)
	}

	// an error on a later line must not be missed
	bad := "{\"stream\":\"Loaded image: a:1\\n\"}\n{\"error\":\"boom\"}\n"
	if err := checkLoadResponse([]byte(bad)); err == nil || err.Error() != "boom" {
		t.Fatalf("got %v, want boom", err)
	}

	if err := checkLoadResponse([]byte("not json")); err == nil {
		t.Fatal("expected an error for a malformed response")
	}
}
