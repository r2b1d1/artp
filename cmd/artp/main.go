package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/r2b1d1/artp/internal/docker"
	"github.com/r2b1d1/artp/internal/github"
	"github.com/r2b1d1/artp/internal/version"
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
		err = writeNewFile(filename, data)
		return actionDoneMsg{message: fmt.Sprintf("Saved to %s", filename), err: err}
	}
}

// writeNewFile saves data to a file that must not exist yet, so an earlier
// download is never overwritten. A failed write leaves no partial file behind.
func writeNewFile(filename string, data []byte) error {
	f, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("%s already exists, move or delete it first", filename)
	}
	if err != nil {
		return err
	}
	if _, err := f.Write(data); err != nil {
		f.Close()
		os.Remove(filename)
		return err
	}
	return f.Close()
}

func dockerLoadCmd(data []byte) tea.Cmd {
	return func() tea.Msg {
		err := docker.Load(data)
		return actionDoneMsg{message: "Image loaded into Docker.", err: err}
	}
}

func main() {
	showVersion := flag.Bool("version", false, "print the version and quit")
	flag.Parse()
	if *showVersion {
		fmt.Println("artp", version.String())
		return
	}

	m := initialModel()
	program = tea.NewProgram(&m, tea.WithAltScreen())
	if _, err := program.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
