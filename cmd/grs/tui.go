package main

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/progress"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/r2b1d1/github-release-service/internal/github"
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

var (
	colorPrimary = lipgloss.AdaptiveColor{Light: "#0369A1", Dark: "#38BDF8"}
	colorMuted   = lipgloss.AdaptiveColor{Light: "#6B7280", Dark: "#9CA3AF"}
	colorError   = lipgloss.AdaptiveColor{Light: "#B91C1C", Dark: "#F87171"}
	colorSuccess = lipgloss.AdaptiveColor{Light: "#15803D", Dark: "#4ADE80"}

	titleStyle    = lipgloss.NewStyle().Bold(true).Foreground(colorPrimary)
	subtitleStyle = lipgloss.NewStyle().Foreground(colorMuted)
	helpStyle     = lipgloss.NewStyle().Foreground(colorMuted)
	selectedStyle = lipgloss.NewStyle().Foreground(colorPrimary).Bold(true)
	normalStyle   = lipgloss.NewStyle()
	errorStyle    = lipgloss.NewStyle().Foreground(colorError)
	successStyle  = lipgloss.NewStyle().Foreground(colorSuccess)
	boxStyle      = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(colorPrimary).Padding(1, 3)
)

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

func (m model) View() string {
	var body string
	switch m.screen {
	case screenOwner:
		body = m.viewOwner()
	case screenRepo:
		body = m.viewRepo()
	case screenToken:
		body = m.viewToken()
	case screenUnlockToken:
		body = m.viewUnlockToken()
	case screenSaveChoice:
		body = m.viewSaveChoice()
	case screenSetPassword:
		body = m.viewSetPassword()
	case screenReleases:
		body = m.viewReleases()
	case screenAssets:
		body = m.viewAssets()
	case screenDownloading:
		body = m.viewDownloading()
	case screenAction:
		body = m.viewAction()
	case screenDone:
		body = m.viewDone()
	case screenError:
		body = m.viewError()
	}

	content := boxStyle.Render(lipgloss.NewStyle().Width(maxBodyWidth).Render(body))
	if m.width > 0 && m.height > 0 {
		return lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, content)
	}
	return content
}

const maxBodyWidth = 64

func (m model) header() string {
	title := titleStyle.Render("GitHub Release Installer")
	if m.owner != "" && m.name != "" {
		info := fmt.Sprintf("%s/%s", m.owner, m.name)
		if m.tokenConfirmed {
			info += "  " + successStyle.Render("🔑 ••••••••")
		}
		title += "\n" + subtitleStyle.Render(info)
	}
	return title + "\n\n"
}

func (m model) viewOwner() string {
	return m.header() +
		"Enter the repository owner (user or organization):\n\n" +
		m.ownerInput.View() + "\n\n" +
		m.inlineErrView() +
		helpStyle.Render("enter continue · esc/ctrl+c quit")
}

func (m model) inlineErrView() string {
	if m.inlineErr == "" {
		return ""
	}
	return errorStyle.Render(m.inlineErr) + "\n\n"
}

func (m model) viewRepo() string {
	body := m.header() +
		fmt.Sprintf("Owner: %s\n\n", m.owner) +
		"Enter the repository name:\n\n" +
		m.repoInput.View() + "\n\n"
	body += m.inlineErrView()
	if m.loading {
		body += m.spinner.View() + " Checking repository access...\n\n"
	}
	body += helpStyle.Render("enter continue · esc back · ctrl+c quit")
	return body
}

func (m model) viewToken() string {
	body := m.header() +
		"This repository needs a personal access token to access.\n" +
		helpStyle.Render("It stays in memory only, unless you choose to save it (encrypted) once it's confirmed working.") + "\n\n" +
		m.tokenInput.View() + "\n\n"
	if m.inlineErr != "" {
		body += errorStyle.Render(m.inlineErr) + "\n\n"
	}
	if m.loading {
		body += m.spinner.View() + " Verifying token...\n\n"
	}
	body += helpStyle.Render("enter continue · ctrl+c quit")
	return body
}

func (m model) viewUnlockToken() string {
	body := m.header() +
		"A saved token was found for this tool.\n" +
		helpStyle.Render("Enter your password to unlock it.") + "\n\n" +
		m.passwordInput.View() + "\n\n"
	if m.inlineErr != "" {
		body += errorStyle.Render(m.inlineErr) + "\n\n"
	}
	if m.loading {
		body += m.spinner.View() + " Verifying token...\n\n"
	}
	body += helpStyle.Render("enter continue · esc use a new token · ctrl+c quit")
	return body
}

func (m model) viewSaveChoice() string {
	body := m.header() + "Save this token (encrypted) for future use?\n\n"
	options := []string{"Yes, save it", "No, just for this run"}
	for i, o := range options {
		if i == m.saveChoiceCursor {
			body += selectedStyle.Render("› "+o) + "\n"
		} else {
			body += normalStyle.Render("  "+o) + "\n"
		}
	}
	body += "\n" + helpStyle.Render("↑/↓ move · enter select · q quit")
	return body
}

func (m model) viewSetPassword() string {
	body := m.header()
	if !m.confirmingPassword {
		body += "Choose a password to encrypt the token with:\n\n" + m.newPasswordInput.View() + "\n\n"
	} else {
		body += "Confirm the password:\n\n" + m.confirmPasswordInput.View() + "\n\n"
	}
	if m.inlineErr != "" {
		body += errorStyle.Render(m.inlineErr) + "\n\n"
	}
	body += helpStyle.Render("enter continue · ctrl+c quit")
	return body
}

func (m model) viewReleases() string {
	body := m.header() + fmt.Sprintf("Releases (page %d):\n\n", m.page)
	for i, r := range m.releases {
		line := fmt.Sprintf("%s  (%s, %d asset(s))", releaseLabel(r), r.PublishedAt, len(r.Assets))
		if i == m.cursor {
			body += selectedStyle.Render("› "+line) + "\n"
		} else {
			body += normalStyle.Render("  "+line) + "\n"
		}
	}
	body += "\n"
	if m.inlineErr != "" {
		body += errorStyle.Render(m.inlineErr) + "\n\n"
	}
	if m.loading {
		body += m.spinner.View() + " Loading...\n\n"
	}
	hints := "↑/↓ move · enter select"
	if m.hasNext {
		hints += " · → next page"
	}
	if m.page > 1 {
		hints += " · ← prev page"
	}
	body += helpStyle.Render(hints + " · q quit")
	return body
}

func (m model) viewAssets() string {
	body := m.header() + fmt.Sprintf("%s has multiple assets, tick the ones to download:\n\n", releaseLabel(m.release))
	for i, a := range m.release.Assets {
		box := "[ ]"
		if m.selected[i] {
			box = "[x]"
		}
		line := fmt.Sprintf("%s %s (%s)", box, a.Name, bytesToSI(a.Size))
		if i == m.assetCursor {
			body += selectedStyle.Render("› "+line) + "\n"
		} else {
			body += normalStyle.Render("  "+line) + "\n"
		}
	}
	body += "\n" + helpStyle.Render(fmt.Sprintf("%d selected", len(m.selected))) + "\n"
	body += helpStyle.Render("↑/↓ move · space tick · a all · enter download · esc back · q quit")
	return body
}

func (m model) viewDownloading() string {
	percent := 0.0
	if m.total > 0 {
		percent = float64(m.read) / float64(m.total)
	}
	title := fmt.Sprintf("Downloading %s...", m.asset.Name)
	if m.queueTotal > 1 {
		title = fmt.Sprintf("Downloading %d/%d: %s...", m.queueTotal-len(m.queue), m.queueTotal, m.asset.Name)
	}
	body := m.header() +
		title + "\n\n" +
		m.progress.ViewAs(percent) + "\n\n" +
		fmt.Sprintf("%s / %s", bytesToSI(m.read), bytesToSI(m.total)) + "\n\n" +
		helpStyle.Render("ctrl+c quit")
	return body
}

func (m model) viewAction() string {
	body := m.header() + fmt.Sprintf("Downloaded %s. What now?\n", m.asset.Name)
	if m.queueTotal > 1 {
		body += helpStyle.Render(fmt.Sprintf("Your choice applies to all %d selected assets.", m.queueTotal)) + "\n"
	}
	body += "\n"
	options := []string{"Save the file only", "Load it into Docker now"}
	for i, o := range options {
		if i == m.actionCursor {
			body += selectedStyle.Render("› "+o) + "\n"
		} else {
			body += normalStyle.Render("  "+o) + "\n"
		}
	}
	body += "\n"
	if m.loading {
		body += m.spinner.View() + " Working...\n\n"
	}
	body += helpStyle.Render("↑/↓ move · enter select · q quit")
	return body
}

func (m model) viewDone() string {
	return m.header() + successStyle.Render(m.doneMsg) + "\n\n" + m.viewEndMenu()
}

func (m model) viewError() string {
	return m.header() + errorStyle.Render(m.fatalErr) + "\n\n" + m.viewEndMenu()
}

func (m model) viewEndMenu() string {
	var body string
	options := []string{"Choose another repository", "Exit"}
	for i, o := range options {
		if i == m.endCursor {
			body += selectedStyle.Render("› "+o) + "\n"
		} else {
			body += normalStyle.Render("  "+o) + "\n"
		}
	}
	return body + "\n" + helpStyle.Render("↑/↓ move · enter select · r restart · q quit")
}

func bytesToSI(b int64) string {
	const unit = 1000

	if b < unit {
		return fmt.Sprintf("%d B", b)
	}

	div, exp := int64(unit), 0
	for n := b / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %cB",
		float64(b)/float64(div), "kMGTPE"[exp])
}
