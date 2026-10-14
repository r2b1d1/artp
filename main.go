package main

import (
    "bufio"
    "fmt"
    "os"
    "strconv"
    "strings"

    "golang.org/x/term"

    "github.com/r2b1d1/gh-release/docker"
    "github.com/r2b1d1/gh-release/github"
)

const releasesPerPage = 10

var stdin = bufio.NewReader(os.Stdin)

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

func promptLine(prompt string) string {
    fmt.Print(prompt)
    line, _ := stdin.ReadString('\n')
    return strings.TrimSpace(line)
}

func promptToken(prompt string) string {
    fmt.Print(prompt)
    fd := int(os.Stdin.Fd())
    if !term.IsTerminal(fd) {
        line, _ := stdin.ReadString('\n')
        return strings.TrimSpace(line)
    }
    token, err := term.ReadPassword(fd)
    fmt.Println()
    if err != nil {
        return ""
    }
    return strings.TrimSpace(string(token))
}

func releaseLabel(r github.Release) string {
    tag := r.TagName
    if tag == "" {
        tag = r.Name
    }
    if tag == "" {
        tag = "(untitled)"
    }
    return fmt.Sprintf("%s (published %s, %d asset(s))", tag, r.PublishedAt, len(r.Assets))
}

func listAndChoose(owner string, name string, token string, releases []github.Release, hasNext bool, page int) (github.Release, error) {
    for {
        fmt.Printf("\nReleases for %s/%s (page %d):\n", owner, name, page)
        for i, r := range releases {
            fmt.Printf("  %d) %s\n", i+1, releaseLabel(r))
        }

        choice := promptLine("[1-" + strconv.Itoa(len(releases)) + "] select  ·  [n] next page  ·  [p] prev page  ·  [q] quit: ")

        switch choice {
        case "q", "Q":
            return github.Release{}, fmt.Errorf("cancelled")
        case "n", "N":
            if !hasNext {
                fmt.Println("Already on the last page.")
                continue
            }
            next, nextHasNext, err := github.ListReleasesPage(owner, name, token, page+1, releasesPerPage)
            if err != nil {
                return github.Release{}, err
            }
            releases, hasNext, page = next, nextHasNext, page+1
        case "p", "P":
            if page <= 1 {
                fmt.Println("Already on the first page.")
                continue
            }
            prev, _, err := github.ListReleasesPage(owner, name, token, page-1, releasesPerPage)
            if err != nil {
                return github.Release{}, err
            }
            releases, hasNext, page = prev, true, page-1
        default:
            idx, err := strconv.Atoi(choice)
            if err != nil || idx < 1 || idx > len(releases) {
                fmt.Println("Invalid selection, try again.")
                continue
            }
            return releases[idx-1], nil
        }
    }
}

func chooseAsset(release github.Release) (github.Asset, error) {
    if len(release.Assets) == 0 {
        return github.Asset{}, fmt.Errorf("release %s has no assets", releaseLabel(release))
    }
    if len(release.Assets) == 1 {
        return release.Assets[0], nil
    }

    for {
        fmt.Println("\nThis release has multiple assets:")
        for i, a := range release.Assets {
            fmt.Printf("  %d) %s (%s)\n", i+1, a.Name, bytesToSI(a.Size))
        }
        choice := promptLine("[1-" + strconv.Itoa(len(release.Assets)) + "] select asset: ")
        idx, err := strconv.Atoi(choice)
        if err != nil || idx < 1 || idx > len(release.Assets) {
            fmt.Println("Invalid selection, try again.")
            continue
        }
        return release.Assets[idx-1], nil
    }
}

func newProgressPrinter() func(read int64, total int64) {
    lastPercent := -1
    return func(read int64, total int64) {
        if total <= 0 {
            fmt.Printf("\r  %s", bytesToSI(read))
            return
        }
        percent := int(float64(read) / float64(total) * 100)
        if percent == lastPercent {
            return
        }
        lastPercent = percent
        fmt.Printf("\r  %s / %s (%d%%)", bytesToSI(read), bytesToSI(total), percent)
    }
}

func main() {
    owner := promptLine("Enter the repository owner: ")
    name := promptLine("Enter the repository name: ")

    token := ""
    releases, hasNext, err := github.ListReleasesPage(owner, name, token, 1, releasesPerPage)
    if err != nil {
        token = promptToken(fmt.Sprintf("This repository requires a token to access (%s/%s) — enter a GitHub personal access token: ", owner, name))
        releases, hasNext, err = github.ListReleasesPage(owner, name, token, 1, releasesPerPage)
        if err != nil {
            fmt.Fprintln(os.Stderr, "Failed to list releases:", err)
            os.Exit(1)
        }
    }

    if len(releases) == 0 {
        fmt.Fprintln(os.Stderr, "No releases found.")
        os.Exit(1)
    }

    release, err := listAndChoose(owner, name, token, releases, hasNext, 1)
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }

    asset, err := chooseAsset(release)
    if err != nil {
        fmt.Fprintln(os.Stderr, err)
        os.Exit(1)
    }

    fmt.Printf("\nDownloading %s:\n", asset.Name)
    tar, err := github.Download(asset, token, newProgressPrinter())
    fmt.Println()
    if err != nil {
        fmt.Fprintln(os.Stderr, "Download failed:", err)
        os.Exit(1)
    }
    fmt.Println("Download complete.")

    choice := promptLine("\n[1] Save the file only  [2] Load it into Docker now: ")
    switch choice {
    case "2":
        if err := docker.Load(tar); err != nil {
            fmt.Fprintln(os.Stderr, "docker load failed:", err)
            os.Exit(1)
        }
        fmt.Println("Image loaded into Docker.")
    default:
        if err := os.WriteFile(asset.Name, tar, 0644); err != nil {
            fmt.Fprintln(os.Stderr, "Failed to save file:", err)
            os.Exit(1)
        }
        fmt.Printf("Saved to %s\n", asset.Name)
    }
}
