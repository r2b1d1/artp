package config

import (
	"strings"
	"testing"
)

const mqttBlock = "mqtt:\n  url: tcp://x:1883\n  topic: t\n"

func TestReposAcceptPlainAndFilteredEntries(t *testing.T) {
	c, err := Load(write(t, `repos:
  - owner/plain
  - name: owner/mono
    tag: 'svc-a-v*'
    assets: ['svc-a-{arch}.tar', 'svc-a-*.tar.gz']
    prereleases: true
    platform: linux/arm64
`+mqttBlock))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Repos) != 2 || c.Repos[0].Name != "owner/plain" || c.Repos[0].Tag != "" {
		t.Fatalf("got %+v", c.Repos)
	}
	m := c.Repos[1]
	if m.Name != "owner/mono" || m.Tag != "svc-a-v*" || len(m.Assets) != 2 || !m.Prereleases || m.Platform != "linux/arm64" {
		t.Fatalf("got %+v", m)
	}
}

func TestReposRejectMistakes(t *testing.T) {
	for name, repos := range map[string]string{
		"misspelled key":      "- name: a/b\n    asets: ['x']",
		"no name":             "- tag: 'v*'",
		"bad tag brace":       "- name: a/b\n    tag: 'v{1}'",
		"empty asset pattern": "- name: a/b\n    assets: ['']",
		"bad platform":        "- name: a/b\n    platform: arm64",
		"platform uppercase":  "- name: a/b\n    platform: Linux/ARM64",
		"listed twice":        "- a/b\n  - A/B",
		"wrong type":          "- name: [a, b]",
	} {
		if _, err := Load(write(t, "repos:\n  "+repos+"\n"+mqttBlock)); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestMisspelledKeyIsNamedInTheError(t *testing.T) {
	_, err := Load(write(t, "repos:\n  - name: a/b\n    asets: ['x']\n"+mqttBlock))
	if err == nil || !strings.Contains(err.Error(), "asets") {
		t.Fatalf("got %v", err)
	}
}

func TestCompileGlob(t *testing.T) {
	type c struct {
		pattern, arch, in string
		want              bool
	}
	for _, tc := range []c{
		{"v*", "amd64", "v1.2.3", true},
		{"v*", "amd64", "x1.2.3", false},
		{"svc-a/v*", "amd64", "svc-a/v1/rc", true}, // * also matches "/"
		{"app-?.tar", "amd64", "app-1.tar", true},
		{"app-?.tar", "amd64", "app-12.tar", false},
		{"a.b", "amd64", "aXb", false}, // dots are literal
		{"app-{arch}.tar", "amd64", "app-amd64.tar", true},
		{"app-{arch}.tar", "amd64", "app-x86_64.tar", true},
		{"app-{arch}.tar", "amd64", "app-x64.tar", true},
		{"app-{arch}.tar", "amd64", "app-arm64.tar", false},
		{"app-{arch}.tar", "arm64", "app-aarch64.tar", true},
		{"app-{arch}.tar", "arm64", "app-amd64.tar", false},
		{"app-{arch}.tar", "riscv64", "app-riscv64.tar", true},
		{"app-{arch}.tar", "amd64", "app-amd64.tar.sha256", false}, // anchored
		{"app", "amd64", "my-app", false},
	} {
		re, err := CompileGlob(tc.pattern, tc.arch)
		if err != nil {
			t.Fatalf("%q: %v", tc.pattern, err)
		}
		if got := re.MatchString(tc.in); got != tc.want {
			t.Errorf("%q (%s) on %q = %v, want %v", tc.pattern, tc.arch, tc.in, got, tc.want)
		}
	}

	for _, bad := range []string{"", "{x}", "a{", "}", "{arch"} {
		if _, err := CompileGlob(bad, "amd64"); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}
