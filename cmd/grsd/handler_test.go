package main

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/r2b1d1/github-release-service/internal/github"
)

type fakes struct {
	latestCalls int
	downloaded  []string
	loaded      int
}

func newTestHandler(f *fakes, allowed ...string) *handler {
	h := &handler{
		log:     slog.New(slog.NewTextHandler(io.Discard, nil)),
		allowed: map[string]bool{},
		latest: func(owner string, name string, token string) (*github.Release, error) {
			f.latestCalls++
			return &github.Release{Assets: []github.Asset{{Name: "a.tar"}, {Name: "b.tar"}}}, nil
		},
		download: func(a github.Asset, token string, _ func(int64, int64)) ([]byte, error) {
			f.downloaded = append(f.downloaded, a.Name)
			return []byte("x"), nil
		},
		load: func([]byte) error { f.loaded++; return nil },
	}
	for _, a := range allowed {
		h.allowed[a] = true
	}
	return h
}

func TestHandleLoadsAllAssetsOfAllowedRepo(t *testing.T) {
	f := &fakes{}
	h := newTestHandler(f, "owner/name")

	h.handle("t", []byte(`{"repo":"Owner/Name"}`)) // matching is case-insensitive

	if f.latestCalls != 1 || len(f.downloaded) != 2 || f.loaded != 2 {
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

	if calls != 2 || f.loaded != 1 {
		t.Fatalf("calls %d loaded %d", calls, f.loaded)
	}
}
