package main

import (
	"strings"
	"testing"

	"github.com/r2b1d1/artp/internal/github"
)

func TestEveryScreenRenders(t *testing.T) {
	m := initialModel()
	m.owner, m.name = "octocat", "hello"
	m.tokenConfirmed = true
	m.releases = []github.Release{{TagName: "v1", Assets: []github.Asset{{Name: "a.tar", Size: 2048}, {Name: "b.tar"}}}}
	m.release = m.releases[0]
	m.asset = m.release.Assets[0]
	m.selected = map[int]bool{1: true}
	m.fatalErr, m.doneMsg = "it broke", "all good"
	m.inlineErr = "careful"

	for s := screenOwner; s <= screenError; s++ {
		m.screen = s
		if out := m.View(); strings.TrimSpace(out) == "" {
			t.Errorf("screen %d rendered nothing", s)
		}
	}
}

func TestAssetListShowsTicks(t *testing.T) {
	m := assetsModel()
	m.selected = map[int]bool{1: true}

	out := m.viewAssets()
	if !strings.Contains(out, "[x] b.tar") || !strings.Contains(out, "[ ] a.tar") {
		t.Fatalf("ticks not rendered:\n%s", out)
	}
	if !strings.Contains(out, "1 selected") {
		t.Fatalf("selection count missing:\n%s", out)
	}
}

func TestBytesToSI(t *testing.T) {
	cases := map[int64]string{0: "0 B", 999: "999 B", 1000: "1.0 kB", 1500000: "1.5 MB"}
	for in, want := range cases {
		if got := bytesToSI(in); got != want {
			t.Errorf("bytesToSI(%d) = %q, want %q", in, got, want)
		}
	}
}
