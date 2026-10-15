package main

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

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

func TestResetForNewRepoKeepsToken(t *testing.T) {
	m := initialModel()
	m.screen = screenDone
	m.owner, m.name = "octocat", "Hello-World"
	m.token = "ghp_example"
	m.tokenConfirmed = true
	m.releases = []github.Release{{Name: "v1"}}
	m.tarData = []byte("data")

	m.resetForNewRepo()

	if m.screen != screenOwner {
		t.Fatalf("got screen %v, want screenOwner", m.screen)
	}
	if m.token != "ghp_example" || !m.tokenConfirmed {
		t.Fatal("expected the session token to be kept")
	}
	if m.releases != nil || m.tarData != nil {
		t.Fatal("expected releases and downloaded data to be cleared")
	}
	if m.ownerInput.Value() != "octocat" {
		t.Fatalf("expected owner pre-filled, got %q", m.ownerInput.Value())
	}
}

func TestHandleReleasesMsgSessionTokenSuccessSkipsSaveChoice(t *testing.T) {
	m := initialModel()
	m.screen = screenRepo
	m.token = "ghp_example"
	m.tokenConfirmed = true

	newModel, _ := m.handleReleasesMsg(releasesMsg{releases: []github.Release{{Name: "v1"}}, page: 1})
	mm := newModel.(*model)

	if mm.screen != screenReleases {
		t.Fatalf("got screen %v, want screenReleases", mm.screen)
	}
}

func TestHandleReleasesMsgSessionTokenFailureAsksForNewToken(t *testing.T) {
	m := initialModel()
	m.screen = screenRepo
	m.token = "ghp_example"
	m.tokenConfirmed = true

	newModel, _ := m.handleReleasesMsg(releasesMsg{err: errors.New("404 not found")})
	mm := newModel.(*model)

	if mm.screen != screenToken {
		t.Fatalf("got screen %v, want screenToken", mm.screen)
	}
	if mm.inlineErr == "" {
		t.Fatal("expected an inline error message")
	}
	if mm.tokenConfirmed {
		t.Fatal("expected tokenConfirmed to be reset to false")
	}
}

func TestDoneScreenRestartAndQuit(t *testing.T) {
	m := initialModel()
	m.screen = screenDone

	m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	if m.screen != screenOwner {
		t.Fatalf("got screen %v, want screenOwner", m.screen)
	}

	m.screen = screenDone
	_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected a quit command")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected q to quit on the done screen")
	}
}

func TestQIsTypedOnTextScreens(t *testing.T) {
	m := initialModel()
	m.screen = screenOwner

	m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if m.ownerInput.Value() != "q" {
		t.Fatalf("expected q to be typed, got %q", m.ownerInput.Value())
	}
}
