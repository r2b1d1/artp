package config

import (
	"os"
	"regexp"
	"testing"
)

// The README's mqtt examples are what users copy; keep them valid.
func TestReadmeMqttExamplesLoad(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}

	blocks := regexp.MustCompile("(?s)```yaml\n(mqtt:.*?)```").FindAllSubmatch(readme, -1)
	if len(blocks) < 4 {
		t.Fatalf("found %d mqtt examples in the README, expected at least 4", len(blocks))
	}

	for i, b := range blocks {
		if _, err := Load(write(t, "repos: [owner/name]\n"+string(b[1]))); err != nil {
			t.Errorf("README example %d does not load: %v\n%s", i+1, err, b[1])
		}
	}
}
