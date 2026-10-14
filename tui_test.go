package main

import (
	"errors"
	"testing"

	"github.com/r2b1d1/gh-release/github"
)

func TestHandleReleasesMsgOffersSaveAfterFreshToken(t *testing.T) {
	m := initialModel()
	m.screen = screenToken
	m.token = "ghp_example"

	newModel, _ := m.handleReleasesMsg(releasesMsg{releases: []github.Release{{Name: "v1"}}, page: 1})
	mm := newModel.(*model)

	if mm.screen != screenSaveChoice {
		t.Fatalf("got screen %v, want screenSaveChoice", mm.screen)
	}
	if !mm.tokenConfirmed {
		t.Fatal("expected tokenConfirmed to be true")
	}
}

func TestHandleReleasesMsgAnonymousSuccessSkipsSaveChoice(t *testing.T) {
	m := initialModel()
	m.screen = screenRepo
	m.token = ""

	newModel, _ := m.handleReleasesMsg(releasesMsg{releases: []github.Release{{Name: "v1"}}, page: 1})
	mm := newModel.(*model)

	if mm.screen != screenReleases {
		t.Fatalf("got screen %v, want screenReleases", mm.screen)
	}
	if mm.tokenConfirmed {
		t.Fatal("expected tokenConfirmed to stay false for an anonymous fetch")
	}
}

func TestHandleReleasesMsgStoredTokenInvalidFallsBackToManualEntry(t *testing.T) {
	m := initialModel()
	m.screen = screenUnlockToken
	m.token = "stale-token"
	m.tokenConfirmed = true

	newModel, _ := m.handleReleasesMsg(releasesMsg{err: errors.New("401 unauthorized")})
	mm := newModel.(*model)

	if mm.screen != screenToken {
		t.Fatalf("got screen %v, want screenToken", mm.screen)
	}
	if mm.token != "" {
		t.Fatalf("expected token cleared, got %q", mm.token)
	}
	if mm.tokenConfirmed {
		t.Fatal("expected tokenConfirmed to be reset to false")
	}
}

func TestHandleReleasesMsgFreshTokenFailureStaysOnTokenScreen(t *testing.T) {
	m := initialModel()
	m.screen = screenToken
	m.token = "bad-token"

	newModel, _ := m.handleReleasesMsg(releasesMsg{err: errors.New("401 unauthorized")})
	mm := newModel.(*model)

	if mm.screen != screenToken {
		t.Fatalf("got screen %v, want screenToken", mm.screen)
	}
	if mm.inlineErr == "" {
		t.Fatal("expected an inline error message")
	}
}
