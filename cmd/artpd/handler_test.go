package main

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/r2b1d1/artp/internal/config"
	"github.com/r2b1d1/artp/internal/docker"
	"github.com/r2b1d1/artp/internal/github"
)

var hostAmd64 = docker.Platform{OS: "linux", Arch: "amd64"}

type fakes struct {
	latestCalls int
	listCalls   int
	downloaded  []string
	loaded      []string
	only        []*docker.Platform
	releases    []github.Release             // what list returns
	platforms   map[string][]docker.Platform // by asset content, what inspect finds
}

// newTestHandler allows the given repos with default rules (latest release, all
// assets, images for linux/amd64).
func newTestHandler(f *fakes, allowed ...string) *handler {
	h := &handler{
		log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		allowed: map[string]*policy{},
		latest: func(owner string, name string, token string) (*github.Release, error) {
			f.latestCalls++
			return &github.Release{Assets: []github.Asset{{Name: "a.tar"}, {Name: "b.tar"}}}, nil
		},
		list: func(owner string, name string, token string, page int, perPage int) ([]github.Release, bool, error) {
			f.listCalls++
			return f.releases, false, nil
		},
		download: func(a github.Asset, token string, _ func(int64, int64)) ([]byte, error) {
			f.downloaded = append(f.downloaded, a.Name)
			return []byte(a.Name), nil
		},
		inspect: func(tar []byte) ([]docker.Platform, error) {
			if p, ok := f.platforms[string(tar)]; ok {
				return p, nil
			}
			return []docker.Platform{hostAmd64}, nil
		},
		load: func(tar []byte, only *docker.Platform) error {
			f.loaded = append(f.loaded, string(tar))
			f.only = append(f.only, only)
			return nil
		},
	}
	for _, a := range allowed {
		h.allowed[a] = mustPolicy(config.Repo{Name: a})
	}
	return h
}

func mustPolicy(r config.Repo) *policy {
	p, err := newPolicy(r, hostAmd64)
	if err != nil {
		panic(err)
	}
	return p
}

func TestHandleLoadsAllAssetsOfAllowedRepo(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f, "owner/name")

	h.handle("t", []byte(`{"repo":"Owner/Name"}`)) // matching is case-insensitive

	if f.latestCalls != 1 || f.listCalls != 0 || len(f.downloaded) != 2 || len(f.loaded) != 2 {
		t.Fatalf("got %+v", f)
	}
}

func TestHandleIgnoresUnlistedMalformedAndOversized(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f, "owner/name")

	h.handle("t", []byte(`{"repo":"evil/other"}`))
	h.handle("t", []byte(`{"repo":`))
	h.handle("t", []byte(`{"repo":"owner/name","pad":"`+string(make([]byte, maxMessageSize))+`"}`))

	if f.latestCalls != 0 {
		t.Fatalf("expected no GitHub calls, got %d", f.latestCalls)
	}
}

func TestHandleKeepsGoingAfterDownloadFailure(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f, "owner/name")
	calls := 0
	h.download = func(a github.Asset, token string, _ func(int64, int64)) ([]byte, error) {
		calls++
		if calls == 1 {
			return nil, errors.New("boom")
		}
		return []byte("x"), nil
	}

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if calls != 2 || len(f.loaded) != 1 {
		t.Fatalf("calls %d loaded %d", calls, len(f.loaded))
	}
}

func rel(tag string, published string, assets ...string) github.Release {
	r := github.Release{TagName: tag, PublishedAt: published}
	for _, a := range assets {
		r.Assets = append(r.Assets, github.Asset{Name: a})
	}
	return r
}

func TestTagFilterPicksTheNewestMatchingRelease(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f)
	h.allowed["owner/mono"] = mustPolicy(config.Repo{Name: "owner/mono", Tag: "svc-a-v*"})

	pre := rel("svc-a-v3.0.0-rc1", "2026-03-01T00:00:00Z", "pre.tar")
	pre.Prerelease = true
	draft := rel("svc-a-v9.9.9", "2026-04-01T00:00:00Z", "draft.tar")
	draft.Draft = true
	f.releases = []github.Release{
		rel("svc-b-v5.0.0", "2026-05-01T00:00:00Z", "b.tar"), // newest, but another product
		draft,
		pre,
		rel("svc-a-v2.0.0", "2026-02-01T00:00:00Z", "a2.tar"),
		rel("svc-a-v1.0.0", "2026-01-01T00:00:00Z", "a1.tar"),
	}

	h.handle("t", []byte(`{"repo":"owner/mono"}`))

	if f.latestCalls != 0 || f.listCalls != 1 || len(f.loaded) != 1 || f.loaded[0] != "a2.tar" {
		t.Fatalf("got %+v", f)
	}
}

func TestPrereleasesAreOptIn(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f)
	h.allowed["owner/name"] = mustPolicy(config.Repo{Name: "owner/name", Prereleases: true})
	pre := rel("v2.0.0-rc1", "2026-02-01T00:00:00Z", "rc.tar")
	pre.Prerelease = true
	f.releases = []github.Release{pre, rel("v1.0.0", "2026-01-01T00:00:00Z", "one.tar")}

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.loaded) != 1 || f.loaded[0] != "rc.tar" {
		t.Fatalf("got %+v", f)
	}
}

func TestNothingIsLoadedWhenNoReleaseOrAssetMatches(t *testing.T) {
	f := &fakes{releases: []github.Release{rel("other-v1", "2026-01-01T00:00:00Z", "x.tar")}}
	h := newTestHandler(f)
	h.allowed["owner/name"] = mustPolicy(config.Repo{Name: "owner/name", Tag: "svc-*"})
	h.handle("t", []byte(`{"repo":"owner/name"}`))

	h.allowed["owner/name"] = mustPolicy(config.Repo{Name: "owner/name", Assets: []string{"nothing-*"}})
	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.downloaded) != 0 {
		t.Fatalf("downloaded %v", f.downloaded)
	}
}

func TestAssetFilterAndArchPlaceholder(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f)
	h.allowed["owner/name"] = mustPolicy(config.Repo{Name: "owner/name", Assets: []string{"app-{arch}.tar"}})
	h.latest = func(string, string, string) (*github.Release, error) {
		r := rel("v1", "", "app-amd64.tar", "app-x86_64.tar", "app-arm64.tar", "app-amd64.tar.sha256", "notes.txt")
		return &r, nil
	}

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.downloaded) != 2 || f.downloaded[0] != "app-amd64.tar" || f.downloaded[1] != "app-x86_64.tar" {
		t.Fatalf("downloaded %v", f.downloaded)
	}
}

func TestImagesForAnotherPlatformAreSkipped(t *testing.T) {
	arm := []docker.Platform{{OS: "linux", Arch: "arm64"}}
	f := &fakes{platforms: map[string][]docker.Platform{"a.tar": arm}}
	h := newTestHandler(f, "owner/name") // default platform: host (linux/amd64)

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.downloaded) != 2 || len(f.loaded) != 1 || f.loaded[0] != "b.tar" {
		t.Fatalf("got %+v", f)
	}
}

func TestPlatformAnyLoadsEverythingWithoutInspecting(t *testing.T) {
	f := &fakes{platforms: map[string][]docker.Platform{"a.tar": {{OS: "linux", Arch: "arm64"}}}}
	h := newTestHandler(f)
	h.allowed["owner/name"] = mustPolicy(config.Repo{Name: "owner/name", Platform: "any"})
	h.inspect = func([]byte) ([]docker.Platform, error) { t.Fatal("inspected"); return nil, nil }

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.loaded) != 2 {
		t.Fatalf("got %+v", f)
	}
}

func TestExplicitPlatform(t *testing.T) {
	arm := []docker.Platform{{OS: "linux", Arch: "arm64"}}
	f := &fakes{platforms: map[string][]docker.Platform{"a.tar": arm}}
	h := newTestHandler(f)
	h.allowed["owner/name"] = mustPolicy(config.Repo{Name: "owner/name", Platform: "linux/arm64"})

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.loaded) != 1 || f.loaded[0] != "a.tar" {
		t.Fatalf("got %+v", f)
	}
}

func TestMultiPlatformTarballImportsOnlyTheHostPlatform(t *testing.T) {
	both := []docker.Platform{{OS: "linux", Arch: "arm64"}, hostAmd64}
	f := &fakes{platforms: map[string][]docker.Platform{"a.tar": both, "b.tar": {hostAmd64}}}
	h := newTestHandler(f, "owner/name")

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.loaded) != 2 || f.only[0] == nil || *f.only[0] != hostAmd64 || f.only[1] != nil {
		t.Fatalf("got %+v only=%v", f, f.only)
	}
}

func TestUnreadableOrUnlabelledImages(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f, "owner/name")
	h.inspect = func(tar []byte) ([]docker.Platform, error) {
		if string(tar) == "a.tar" {
			return nil, errors.New("not an image tarball")
		}
		return nil, nil // says nothing about its platform
	}

	h.handle("t", []byte(`{"repo":"owner/name"}`))

	if len(f.loaded) != 1 || f.loaded[0] != "b.tar" {
		t.Fatalf("got %+v", f)
	}
}
