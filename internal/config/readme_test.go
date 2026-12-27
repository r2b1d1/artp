package config

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The YAML blocks starting with key, from the README and the docs pages.
func examples(t *testing.T, key string) [][]byte {
	t.Helper()
	pages, err := filepath.Glob("../../docs/*.md")
	if err != nil || len(pages) == 0 {
		t.Fatalf("no docs pages: %v", err)
	}
	var found [][]byte
	for _, page := range append(pages, "../../README.md") {
		text, err := os.ReadFile(page)
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range regexp.MustCompile("(?s)```yaml\n("+key+":.*?)```").FindAllSubmatch(text, -1) {
			found = append(found, m[1])
		}
	}
	return found
}

// The mqtt examples are what users copy; keep them valid.
func TestDocumentedMqttExamplesLoad(t *testing.T) {
	blocks := examples(t, "mqtt")
	if len(blocks) < 8 {
		t.Fatalf("found %d mqtt examples, expected at least 8", len(blocks))
	}

	for i, b := range blocks {
		if _, err := Load(write(t, "repos: [owner/name]\n"+string(b))); err != nil {
			t.Errorf("example %d does not load: %v\n%s", i+1, err, b)
		}
	}
}

// The repos examples are copied too, and must load and say what they claim.
func TestDocumentedReposExamplesLoad(t *testing.T) {
	blocks := examples(t, "repos")
	if len(blocks) < 2 {
		t.Fatalf("found %d repos examples, expected at least 2", len(blocks))
	}
	for i, b := range blocks {
		c, err := Load(write(t, string(b)+"mqtt:\n  url: tcp://x:1883\n  topic: t\n"))
		if err != nil {
			t.Errorf("repos example %d does not load: %v\n%s", i+1, err, b)
			continue
		}
		if len(c.Repos) == 0 {
			t.Errorf("repos example %d is empty", i+1)
		}
	}
}

func TestExampleConfigLoads(t *testing.T) {
	c, err := Load("../../examples/artpd.yaml")
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Repos) != 2 || c.Repos[1].Tag == "" || len(c.Repos[1].Assets) != 1 {
		t.Fatalf("got %+v", c.Repos)
	}
}
