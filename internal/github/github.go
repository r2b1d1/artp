// Package github is a small client for the GitHub releases API.
package github

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

// apiBase is a variable so tests can point the client at a local server.
var apiBase = "https://api.github.com"

const (
	// maxAPIBody bounds a JSON response, so a misbehaving server can't make
	// us buffer without limit.
	maxAPIBody = 16 << 20
)

var (
	apiClient      = &http.Client{Timeout: 30 * time.Second}
	downloadClient = &http.Client{Transport: &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		TLSHandshakeTimeout:   15 * time.Second,
		ResponseHeaderTimeout: 30 * time.Second,
	}}

	validName = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)
)

type Asset struct {
	Name      string `json:"name"`
	Url       string `json:"url"`
	CreatedAt string `json:"created_at"`
	Size      int64  `json:"size"`
}

type Release struct {
	Name        string  `json:"name"`
	TagName     string  `json:"tag_name"`
	CreatedAt   string  `json:"created_at"`
	PublishedAt string  `json:"published_at"`
	Draft       bool    `json:"draft"`
	Prerelease  bool    `json:"prerelease"`
	Assets      []Asset `json:"assets"`
}

// ValidName reports whether s is acceptable as a repository owner or name.
func ValidName(s string) bool {
	return s != "." && s != ".." && validName.MatchString(s)
}

// ParseRepo splits "owner/name" and validates both parts.
func ParseRepo(repo string) (owner string, name string, err error) {
	owner, name, ok := strings.Cut(repo, "/")
	if !ok || !ValidName(owner) || !ValidName(name) {
		return "", "", fmt.Errorf("invalid repository %q, expected owner/name", repo)
	}
	return owner, name, nil
}

func releasesURL(owner string, name string) (string, error) {
	if !ValidName(owner) || !ValidName(name) {
		return "", fmt.Errorf("invalid repository %q", owner+"/"+name)
	}
	return fmt.Sprintf("%s/repos/%s/%s/releases", apiBase, url.PathEscape(owner), url.PathEscape(name)), nil
}

func buildRequest(url string, download bool, token string) (*http.Request, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}

	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	req.Header.Set("User-Agent", "artp")

	if download {
		req.Header.Set("Accept", "application/octet-stream")
	} else {
		req.Header.Set("Accept", "application/vnd.github+json")
		req.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	}

	return req, nil
}

func hasNextPage(linkHeader string) bool {
	for _, part := range strings.Split(linkHeader, ",") {
		if strings.Contains(part, `rel="next"`) {
			return true
		}
	}
	return false
}

func getJSON(url string, token string, out any) (http.Header, error) {
	req, err := buildRequest(url, false, token)
	if err != nil {
		return nil, err
	}

	res, err := apiClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("request failed: %s", res.Status)
	}

	body, err := io.ReadAll(io.LimitReader(res.Body, maxAPIBody+1))
	if err != nil {
		return nil, err
	}
	if len(body) > maxAPIBody {
		return nil, errors.New("response too large")
	}

	return res.Header, json.Unmarshal(body, out)
}

// ListReleasesPage returns one page of releases and whether another follows.
func ListReleasesPage(owner string, name string, token string, page int, perPage int) ([]Release, bool, error) {
	base, err := releasesURL(owner, name)
	if err != nil {
		return nil, false, err
	}

	releases := []Release{}
	header, err := getJSON(fmt.Sprintf("%s?page=%d&per_page=%d", base, page, perPage), token, &releases)
	if err != nil {
		return nil, false, err
	}

	return releases, hasNextPage(header.Get("Link")), nil
}

// LatestRelease returns the latest published release of a repository.
func LatestRelease(owner string, name string, token string) (*Release, error) {
	base, err := releasesURL(owner, name)
	if err != nil {
		return nil, err
	}

	release := &Release{}
	if _, err := getJSON(base+"/latest", token, release); err != nil {
		return nil, err
	}

	return release, nil
}

// Download fetches an asset into memory. When the asset size is known the
// download is refused if it grows past it.
func Download(asset Asset, token string, onProgress func(read int64, total int64)) ([]byte, error) {
	req, err := buildRequest(asset.Url, true, token)
	if err != nil {
		return nil, err
	}

	res, err := downloadClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	if res.StatusCode >= 300 {
		return nil, fmt.Errorf("download failed: %s", res.Status)
	}

	reader := io.Reader(res.Body)
	if asset.Size > 0 {
		reader = io.LimitReader(reader, asset.Size+1)
	}
	if onProgress != nil {
		reader = &progressReader{r: reader, total: asset.Size, onProgress: onProgress}
	}

	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, err
	}
	if asset.Size > 0 && int64(len(data)) > asset.Size {
		return nil, errors.New("download larger than the size GitHub reported")
	}

	return data, nil
}

type progressReader struct {
	r          io.Reader
	read       int64
	total      int64
	onProgress func(read int64, total int64)
}

func (p *progressReader) Read(buf []byte) (int, error) {
	n, err := p.r.Read(buf)
	p.read += int64(n)
	p.onProgress(p.read, p.total)
	return n, err
}
