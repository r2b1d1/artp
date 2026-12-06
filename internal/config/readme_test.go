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

// The repos examples are copied too, and must load and say what they claim.
func TestReadmeReposExamplesLoad(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}

	blocks := regexp.MustCompile("(?s)```yaml\n(repos:.*?)```").FindAllSubmatch(readme, -1)
	if len(blocks) == 0 {
		t.Fatal("found no repos examples in the README")
	}
	for i, b := range blocks {
		c, err := Load(write(t, string(b[1])+"mqtt:\n  url: tcp://x:1883\n  topic: t\n"))
		if err != nil {
			t.Errorf("README repos example %d does not load: %v\n%s", i+1, err, b[1])
			continue
		}
		if len(c.Repos) == 0 {
			t.Errorf("README repos example %d is empty", i+1)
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
