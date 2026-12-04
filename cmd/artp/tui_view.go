package main

import (
	"fmt"

	"github.com/charmbracelet/lipgloss"
)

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

// menuLine renders one selectable row, marking the highlighted one.
func menuLine(text string, selected bool) string {
	if selected {
		return selectedStyle.Render("› "+text) + "\n"
	}
	return normalStyle.Render("  "+text) + "\n"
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
	title := titleStyle.Render("Artp")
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
		body += menuLine(o, i == m.saveChoiceCursor)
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
		body += menuLine(line, i == m.cursor)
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
		body += menuLine(line, i == m.assetCursor)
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
		body += menuLine(o, i == m.actionCursor)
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
		body += menuLine(o, i == m.endCursor)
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
