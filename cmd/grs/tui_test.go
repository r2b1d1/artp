package main

import (
	"errors"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/r2b1d1/github-release-service/internal/github"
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

func assetsModel() *model {
	m := initialModel()
	m.screen = screenAssets
	m.release = github.Release{TagName: "v1", Assets: []github.Asset{{Name: "a.tar"}, {Name: "b.tar"}, {Name: "c.tar"}}}
	return &m
}

func key(s string) tea.KeyMsg {
	if s == "enter" {
		return tea.KeyMsg{Type: tea.KeyEnter}
	}
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestAssetsSpaceTogglesAndAToggleAll(t *testing.T) {
	m := assetsModel()

	m.Update(key(" "))
	if !m.selected[0] || len(m.selected) != 1 {
		t.Fatalf("expected only asset 0 selected, got %v", m.selected)
	}
	m.Update(key(" "))
	if len(m.selected) != 0 {
		t.Fatal("expected second space to untick")
	}
	m.Update(key("a"))
	if len(m.selected) != 3 {
		t.Fatalf("expected all selected, got %v", m.selected)
	}
	m.Update(key("a"))
	if len(m.selected) != 0 {
		t.Fatal("expected a to clear when all were selected")
	}
}

func TestAssetsEnterWithoutSelectionDownloadsHighlighted(t *testing.T) {
	m := assetsModel()
	m.assetCursor = 1

	_, cmd := m.Update(key("enter"))

	if cmd == nil || m.screen != screenDownloading || m.asset.Name != "b.tar" || m.queueTotal != 1 {
		t.Fatalf("got screen %v asset %q total %d", m.screen, m.asset.Name, m.queueTotal)
	}
}

func TestBatchRunsQueueAndReusesActionChoice(t *testing.T) {
	m := assetsModel()
	m.Update(key("a"))
	m.Update(key("enter"))
	if m.asset.Name != "a.tar" || len(m.queue) != 2 {
		t.Fatalf("expected a.tar downloading with 2 queued, got %q/%d", m.asset.Name, len(m.queue))
	}

	// first download asks what to do
	m.Update(downloadDoneMsg{data: []byte("x")})
	if m.screen != screenAction {
		t.Fatalf("got screen %v, want screenAction", m.screen)
	}
	_, cmd := m.Update(key("enter"))
	if cmd == nil || m.batchAction != 0 {
		t.Fatal("expected the save choice to be remembered")
	}

	// finishing it moves on to b.tar without asking again
	m.Update(actionDoneMsg{message: "Saved to a.tar"})
	if m.screen != screenDownloading || m.asset.Name != "b.tar" {
		t.Fatalf("got screen %v asset %q", m.screen, m.asset.Name)
	}
	_, cmd = m.Update(downloadDoneMsg{data: []byte("x")})
	if cmd == nil || m.screen != screenDownloading {
		t.Fatal("expected the remembered action to run straight away")
	}
	m.Update(actionDoneMsg{message: "Saved to b.tar"})
	m.Update(downloadDoneMsg{data: []byte("x")})
	m.Update(actionDoneMsg{message: "Saved to c.tar"})

	if m.screen != screenDone || len(m.successes) != 3 || m.doneMsg == "" {
		t.Fatalf("got screen %v successes %d", m.screen, len(m.successes))
	}
}

func TestBatchContinuesAfterFailureAndReportsIt(t *testing.T) {
	m := assetsModel()
	m.Update(key(" "))
	m.assetCursor = 1
	m.Update(key(" "))
	m.Update(key("enter"))

	m.Update(downloadDoneMsg{err: errors.New("boom")})
	if m.screen != screenDownloading || m.asset.Name != "b.tar" {
		t.Fatalf("expected to continue with b.tar, got %v %q", m.screen, m.asset.Name)
	}
	m.Update(downloadDoneMsg{data: []byte("x")})
	m.Update(key("enter"))
	m.Update(actionDoneMsg{message: "Saved to b.tar"})

	if m.screen != screenError || len(m.failures) != 1 || len(m.successes) != 1 {
		t.Fatalf("got screen %v failures %d successes %d", m.screen, len(m.failures), len(m.successes))
	}
}

func TestSafeFilename(t *testing.T) {
	cases := map[string]string{
		"app.tar":          "app.tar",
		"../../etc/passwd": "passwd",
		"/abs/x.tar":       "x.tar",
		"a/b/c.tar":        "c.tar",
	}
	for in, want := range cases {
		got, err := safeFilename(in)
		if err != nil || got != want {
			t.Errorf("safeFilename(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, bad := range []string{"", ".", "..", "/"} {
		if _, err := safeFilename(bad); err == nil {
			t.Errorf("safeFilename(%q) should fail", bad)
		}
	}
}

func TestOwnerAndRepoInputsAreValidated(t *testing.T) {
	m := initialModel()
	m.ownerInput.SetValue("../evil")
	m.Update(key("enter"))
	if m.screen != screenOwner || m.inlineErr == "" {
		t.Fatalf("invalid owner accepted: screen %v", m.screen)
	}

	m.ownerInput.SetValue("octocat")
	m.Update(key("enter"))
	if m.screen != screenRepo || m.inlineErr != "" {
		t.Fatalf("valid owner rejected: screen %v err %q", m.screen, m.inlineErr)
	}
	m.repoInput.SetValue("a/b")
	_, cmd := m.Update(key("enter"))
	if cmd != nil || m.loading || m.inlineErr == "" {
		t.Fatal("invalid repo name should be rejected without a request")
	}
}
