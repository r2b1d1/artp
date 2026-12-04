package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/r2b1d1/github-release-service/internal/docker"
	"github.com/r2b1d1/github-release-service/internal/github"
)

var program *tea.Program

func fetchReleasesCmd(owner string, name string, token string, page int) tea.Cmd {
	return func() tea.Msg {
		releases, hasNext, err := github.ListReleasesPage(owner, name, token, page, releasesPerPage)
		return releasesMsg{releases: releases, hasNext: hasNext, page: page, err: err}
	}
}

func downloadCmd(asset github.Asset, token string) tea.Cmd {
	return func() tea.Msg {
		data, err := github.Download(asset, token, func(read int64, total int64) {
			program.Send(downloadProgressMsg{read: read, total: total})
		})
		return downloadDoneMsg{data: data, err: err}
	}
}

// safeFilename keeps only the final path element of an asset name, so a
// hostile name can't make us write outside the current directory.
func safeFilename(name string) (string, error) {
	base := filepath.Base(filepath.Clean("/" + name))
	if base == "/" || base == "." || base == ".." {
		return "", errors.New("the asset has no usable file name")
	}
	return base, nil
}

func saveCmd(assetName string, data []byte) tea.Cmd {
	return func() tea.Msg {
		filename, err := safeFilename(assetName)
		if err != nil {
			return actionDoneMsg{err: err}
		}
		err = os.WriteFile(filename, data, 0644)
		return actionDoneMsg{message: fmt.Sprintf("Saved to %s", filename), err: err}
	}
}

func dockerLoadCmd(data []byte) tea.Cmd {
	return func() tea.Msg {
		err := docker.Load(data)
		return actionDoneMsg{message: "Image loaded into Docker.", err: err}
	}
}

func main() {
	m := initialModel()
	program = tea.NewProgram(&m, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
