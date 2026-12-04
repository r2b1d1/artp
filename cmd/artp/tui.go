package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/r2b1d1/artp/internal/github"
)

const releasesPerPage = 10

type screen int

const (
	screenOwner screen = iota
	screenRepo
	screenUnlockToken
	screenToken
	screenSaveChoice
	screenSetPassword
	screenReleases
	screenAssets
	screenDownloading
	screenAction
	screenDone
	screenError
)

type releasesMsg struct {
	releases []github.Release
	hasNext  bool
	page     int
	err      error
}

type downloadProgressMsg struct {
	read  int64
	total int64
}

type downloadDoneMsg struct {
	data []byte
	err  error
}

type actionDoneMsg struct {
	message string
	err     error
}

type model struct {
	screen screen
	width  int
	height int

	ownerInput           textinput.Model
	repoInput            textinput.Model
	tokenInput           textinput.Model
	passwordInput        textinput.Model
	newPasswordInput     textinput.Model
	confirmPasswordInput textinput.Model
	confirmingPassword   bool
	saveChoiceCursor     int

	owner          string
	name           string
	token          string
	tokenConfirmed bool

	loading bool
	spinner spinner.Model

	releases    []github.Release
	page        int
	hasNext     bool
	cursor      int
	release     github.Release
	assetCursor int
	asset       github.Asset

	progress progress.Model
	read     int64
	total    int64
	tarData  []byte

	actionCursor int
	endCursor    int

	// batch download: assets ticked on the asset screen are fetched one after
	// another; the action chosen for the first one is reused for the rest.
	selected    map[int]bool
	queue       []github.Asset
	queueTotal  int
	batchAction int // -1 until the user has chosen save/docker for this batch
	successes   []string
	failures    []string

	inlineErr string
	fatalErr  string
	doneMsg   string
}

func initialModel() model {
	owner := textinput.New()
	owner.Placeholder = "octocat"
	owner.Focus()
	owner.CharLimit = 100
	owner.Width = 40

	repo := textinput.New()
	repo.Placeholder = "Hello-World"
	repo.CharLimit = 100
	repo.Width = 40

	token := textinput.New()
	token.Placeholder = "ghp_xxxxxxxxxxxxxxxxxxxx"
	token.CharLimit = 255
	token.Width = 50

	password := textinput.New()
	password.Placeholder = "password"
	password.EchoMode = textinput.EchoPassword
	password.EchoCharacter = '•'
	password.CharLimit = 255
	password.Width = 40

	newPassword := textinput.New()
	newPassword.Placeholder = "password"
	newPassword.EchoMode = textinput.EchoPassword
	newPassword.EchoCharacter = '•'
	newPassword.CharLimit = 255
	newPassword.Width = 40

	confirmPassword := textinput.New()
	confirmPassword.Placeholder = "password"
	confirmPassword.EchoMode = textinput.EchoPassword
	confirmPassword.EchoCharacter = '•'
	confirmPassword.CharLimit = 255
	confirmPassword.Width = 40

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = selectedStyle

	p := progress.New(progress.WithGradient("#0077B6", "#00B4D8"))

	return model{
		screen:               screenOwner,
		ownerInput:           owner,
		repoInput:            repo,
		tokenInput:           token,
		passwordInput:        password,
		newPasswordInput:     newPassword,
		confirmPasswordInput: confirmPassword,
		spinner:              s,
		progress:             p,
		page:                 1,
		selected:             map[int]bool{},
		batchAction:          -1,
	}
}

func (m model) Init() tea.Cmd {
	return tea.Batch(textinput.Blink, m.spinner.Tick)
}

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.progress.Width = min(50, m.width-10)
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "ctrl+q":
			return m, tea.Quit
		case "q":
			if !m.isTextScreen() {
				return m, tea.Quit
			}
		}
		return m.handleKey(msg)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case releasesMsg:
		return m.handleReleasesMsg(msg)

	case downloadProgressMsg:
		m.read, m.total = msg.read, msg.total
		return m, nil

	case downloadDoneMsg:
		m.loading = false
		if msg.err != nil {
			m.failures = append(m.failures, m.resultLine(fmt.Sprintf("download failed: %s", msg.err)))
			return m, m.nextOrFinish()
		}
		m.tarData = msg.data
		if m.batchAction >= 0 {
			m.loading = true
			return m, m.actionCmd(m.batchAction)
		}
		m.screen = screenAction
		return m, nil

	case actionDoneMsg:
		m.loading = false
		m.tarData = nil
		if msg.err != nil {
			m.failures = append(m.failures, m.resultLine(msg.err.Error()))
		} else {
			m.successes = append(m.successes, m.resultLine(msg.message))
		}
		return m, m.nextOrFinish()
	}

	return m, nil
}

func (m *model) handleReleasesMsg(msg releasesMsg) (tea.Model, tea.Cmd) {
	m.loading = false
	if msg.err != nil {
		switch m.screen {
		case screenUnlockToken:
			m.inlineErr = "The stored token is no longer valid for this repository."
			m.token = ""
			m.tokenConfirmed = false
			m.screen = screenToken
			m.tokenInput.SetValue("")
			m.tokenInput.Focus()
		case screenToken:
			m.inlineErr = fmt.Sprintf("That token didn't work: %s", msg.err)
			m.tokenInput.SetValue("")
		default: // screenRepo
			if m.token != "" {
				// the token remembered from earlier in this session can't reach this repo
				m.inlineErr = fmt.Sprintf("Your current token can't access %s/%s: %s", m.owner, m.name, msg.err)
				m.tokenConfirmed = false
				m.screen = screenToken
				m.tokenInput.SetValue("")
				m.tokenInput.Focus()
				return m, nil
			}
			m.inlineErr = ""
			if tokenFileExists() {
				m.screen = screenUnlockToken
				m.passwordInput.SetValue("")
				m.passwordInput.Focus()
			} else {
				m.screen = screenToken
				m.tokenInput.Focus()
			}
		}
		return m, nil
	}

	if len(msg.releases) == 0 {
		m.fatalErr = "No releases found for this repository."
		m.screen = screenError
		return m, nil
	}

	m.releases = msg.releases
	m.hasNext = msg.hasNext
	m.page = msg.page
	m.cursor = 0
	m.inlineErr = ""

	if m.token != "" {
		m.tokenConfirmed = true
	}

	if m.screen == screenToken {
		// a freshly typed-in token just validated successfully; offer to store it
		m.screen = screenSaveChoice
		m.saveChoiceCursor = 0
		return m, nil
	}

	m.screen = screenReleases
	return m, nil
}

func (m *model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch m.screen {
	case screenOwner:
		if msg.String() == "esc" {
			return m, tea.Quit
		}
		return m.updateTextInput(&m.ownerInput, msg, func() (tea.Model, tea.Cmd) {
			if strings.TrimSpace(m.ownerInput.Value()) == "" {
				return m, nil
			}
			if !github.ValidName(strings.TrimSpace(m.ownerInput.Value())) {
				m.inlineErr = "That isn't a valid owner name (letters, digits, . _ - only)."
				return m, nil
			}
			m.inlineErr = ""
			m.owner = strings.TrimSpace(m.ownerInput.Value())
			m.screen = screenRepo
			m.repoInput.Focus()
			return m, textinput.Blink
		})

	case screenRepo:
		if msg.String() == "esc" && !m.loading {
			m.screen = screenOwner
			m.ownerInput.Focus()
			return m, textinput.Blink
		}
		return m.updateTextInput(&m.repoInput, msg, func() (tea.Model, tea.Cmd) {
			if strings.TrimSpace(m.repoInput.Value()) == "" {
				return m, nil
			}
			if !github.ValidName(strings.TrimSpace(m.repoInput.Value())) {
				m.inlineErr = "That isn't a valid repository name (letters, digits, . _ - only)."
				return m, nil
			}
			m.inlineErr = ""
			m.name = strings.TrimSpace(m.repoInput.Value())
			m.loading = true
			return m, fetchReleasesCmd(m.owner, m.name, m.token, 1)
		})

	case screenToken:
		return m.updateTextInput(&m.tokenInput, msg, func() (tea.Model, tea.Cmd) {
			if strings.TrimSpace(m.tokenInput.Value()) == "" {
				return m, nil
			}
			m.token = strings.TrimSpace(m.tokenInput.Value())
			m.inlineErr = ""
			m.loading = true
			return m, fetchReleasesCmd(m.owner, m.name, m.token, 1)
		})

	case screenUnlockToken:
		if msg.String() == "esc" {
			m.inlineErr = ""
			m.screen = screenToken
			m.tokenInput.Focus()
			return m, nil
		}
		return m.updateTextInput(&m.passwordInput, msg, func() (tea.Model, tea.Cmd) {
			password := m.passwordInput.Value()
			if password == "" {
				return m, nil
			}
			token, err := loadToken(password)
			if err != nil {
				m.inlineErr = "Incorrect password, or the stored token file is corrupted."
				m.passwordInput.SetValue("")
				return m, nil
			}
			m.token = token
			m.inlineErr = ""
			m.loading = true
			return m, fetchReleasesCmd(m.owner, m.name, m.token, 1)
		})

	case screenSaveChoice:
		switch msg.String() {
		case "up", "k", "down", "j":
			m.saveChoiceCursor = 1 - m.saveChoiceCursor
		case "enter":
			if m.saveChoiceCursor == 0 {
				m.screen = screenSetPassword
				m.confirmingPassword = false
				m.newPasswordInput.SetValue("")
				m.newPasswordInput.Focus()
			} else {
				m.screen = screenReleases
			}
		}
		return m, nil

	case screenSetPassword:
		if !m.confirmingPassword {
			return m.updateTextInput(&m.newPasswordInput, msg, func() (tea.Model, tea.Cmd) {
				if m.newPasswordInput.Value() == "" {
					return m, nil
				}
				m.confirmingPassword = true
				m.inlineErr = ""
				m.confirmPasswordInput.SetValue("")
				m.confirmPasswordInput.Focus()
				return m, nil
			})
		}
		return m.updateTextInput(&m.confirmPasswordInput, msg, func() (tea.Model, tea.Cmd) {
			if m.confirmPasswordInput.Value() != m.newPasswordInput.Value() {
				m.inlineErr = "Passwords didn't match, try again."
				m.confirmingPassword = false
				m.newPasswordInput.SetValue("")
				m.newPasswordInput.Focus()
				return m, nil
			}
			if err := saveToken(m.token, m.newPasswordInput.Value()); err != nil {
				m.inlineErr = fmt.Sprintf("Failed to save token: %s", err)
			} else {
				m.inlineErr = ""
			}
			m.confirmingPassword = false
			m.screen = screenReleases
			return m, nil
		})

	case screenReleases:
		switch msg.String() {
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "down", "j":
			if m.cursor < len(m.releases)-1 {
				m.cursor++
			}
		case "right", "l", "n":
			if m.hasNext && !m.loading {
				m.loading = true
				return m, fetchReleasesCmd(m.owner, m.name, m.token, m.page+1)
			}
		case "left", "h", "p":
			if m.page > 1 && !m.loading {
				m.loading = true
				return m, fetchReleasesCmd(m.owner, m.name, m.token, m.page-1)
			}
		case "enter":
			m.release = m.releases[m.cursor]
			if len(m.release.Assets) == 0 {
				m.inlineErr = fmt.Sprintf("%s has no assets.", releaseLabel(m.release))
				return m, nil
			}
			m.inlineErr = ""
			if len(m.release.Assets) == 1 {
				return m, m.startBatch([]github.Asset{m.release.Assets[0]})
			}
			m.assetCursor = 0
			m.selected = map[int]bool{}
			m.screen = screenAssets
		}
		return m, nil

	case screenAssets:
		switch msg.String() {
		case "up", "k":
			if m.assetCursor > 0 {
				m.assetCursor--
			}
		case "down", "j":
			if m.assetCursor < len(m.release.Assets)-1 {
				m.assetCursor++
			}
		case " ", "x":
			if m.selected[m.assetCursor] {
				delete(m.selected, m.assetCursor)
			} else {
				m.selected[m.assetCursor] = true
			}
		case "a":
			if len(m.selected) == len(m.release.Assets) {
				m.selected = map[int]bool{}
			} else {
				for i := range m.release.Assets {
					m.selected[i] = true
				}
			}
		case "esc":
			m.screen = screenReleases
		case "enter":
			// nothing ticked: download just the highlighted asset
			var assets []github.Asset
			for i, a := range m.release.Assets {
				if m.selected[i] {
					assets = append(assets, a)
				}
			}
			if len(assets) == 0 {
				assets = []github.Asset{m.release.Assets[m.assetCursor]}
			}
			return m, m.startBatch(assets)
		}
		return m, nil

	case screenAction:
		switch msg.String() {
		case "up", "k", "down", "j":
			m.actionCursor = 1 - m.actionCursor
		case "enter":
			m.loading = true
			m.batchAction = m.actionCursor
			return m, m.actionCmd(m.actionCursor)
		}
		return m, nil

	case screenDone, screenError:
		switch msg.String() {
		case "up", "k", "down", "j":
			m.endCursor = 1 - m.endCursor
		case "r":
			m.resetForNewRepo()
			return m, textinput.Blink
		case "enter":
			if m.endCursor == 1 {
				return m, tea.Quit
			}
			m.resetForNewRepo()
			return m, textinput.Blink
		}
		return m, nil
	}

	return m, nil
}

func (m *model) resetBatch() {
	m.queue, m.queueTotal = nil, 0
	m.batchAction = -1
	m.successes, m.failures = nil, nil
}

// startBatch begins downloading the given assets one after another.
func (m *model) startBatch(assets []github.Asset) tea.Cmd {
	m.resetBatch()
	m.queue = assets
	m.queueTotal = len(assets)
	m.inlineErr = ""
	return m.nextOrFinish()
}

// nextOrFinish starts the next queued download, or shows the summary once the
// queue is empty.
func (m *model) nextOrFinish() tea.Cmd {
	if len(m.queue) > 0 {
		m.asset, m.queue = m.queue[0], m.queue[1:]
		m.loading = true
		m.read, m.total = 0, m.asset.Size
		m.screen = screenDownloading
		return downloadCmd(m.asset, m.token)
	}
	m.loading = false
	if len(m.failures) > 0 {
		m.fatalErr = strings.Join(append(m.failures, m.successes...), "\n")
		m.screen = screenError
	} else {
		m.doneMsg = strings.Join(m.successes, "\n")
		m.screen = screenDone
	}
	return nil
}

func (m *model) actionCmd(action int) tea.Cmd {
	if action == 0 {
		return saveCmd(m.asset.Name, m.tarData)
	}
	return dockerLoadCmd(m.tarData)
}

// resultLine prefixes a result with the asset name when several were queued.
func (m *model) resultLine(text string) string {
	if m.queueTotal > 1 {
		return fmt.Sprintf("%s: %s", m.asset.Name, text)
	}
	return text
}

// isTextScreen reports whether the current screen has a focused text input,
// where a plain "q" must be typed rather than treated as quit.
func (m *model) isTextScreen() bool {
	switch m.screen {
	case screenOwner, screenRepo, screenToken, screenUnlockToken, screenSetPassword:
		return true
	}
	return false
}

// resetForNewRepo returns to the owner screen for another install, keeping
// the token already unlocked in this session so it isn't asked for again.
func (m *model) resetForNewRepo() {
	prevOwner := m.owner

	m.owner, m.name = "", ""
	m.releases = nil
	m.page = 1
	m.hasNext = false
	m.cursor, m.assetCursor, m.actionCursor, m.endCursor = 0, 0, 0, 0
	m.release = github.Release{}
	m.asset = github.Asset{}
	m.read, m.total = 0, 0
	m.tarData = nil
	m.loading = false
	m.selected = map[int]bool{}
	m.resetBatch()
	m.inlineErr, m.fatalErr, m.doneMsg = "", "", ""

	m.ownerInput.SetValue(prevOwner)
	m.ownerInput.CursorEnd()
	m.ownerInput.Focus()
	m.repoInput.SetValue("")
	m.repoInput.Blur()
	m.screen = screenOwner
}

func (m *model) updateTextInput(input *textinput.Model, msg tea.KeyMsg, onEnter func() (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	if msg.String() == "enter" {
		return onEnter()
	}
	var cmd tea.Cmd
	*input, cmd = input.Update(msg)
	return m, cmd
}

func releaseLabel(r github.Release) string {
	tag := r.TagName
	if tag == "" {
		tag = r.Name
	}
	if tag == "" {
		tag = "(untitled)"
	}
	return tag
}
