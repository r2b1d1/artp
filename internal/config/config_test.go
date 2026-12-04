package config

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "conf.yaml")
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoadValid(t *testing.T) {
	c, err := Load(write(t, "repos: [a/b]\nmqtt:\n  url: tcp://x:1883\n  topic: t\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Mqtt.Topic != "t" || len(c.Repos) != 1 || c.Logging.Level != 3 {
		t.Fatalf("got %+v", c)
	}
}

func TestLoadRejectsMissingRequired(t *testing.T) {
	for _, bad := range []string{"repos: [a/b]\n", "mqtt:\n  url: u\n  topic: t\n", "{{"} {
		if _, err := Load(write(t, bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := Load(filepath.Join(t.TempDir(), "missing.yaml")); err == nil {
		t.Error("accepted a missing file")
	}
}
