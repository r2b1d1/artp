package github

import (
    "fmt"
    "io"
    "net/http"
    "strings"
    "encoding/json"
    "github.com/r2b1d1/gh-release/logger"
)

type Asset struct {
    Name string `json:"name"`
    Url string `json:"url"`
    CreatedAt string `json:"created_at"`
    Size int64 `json:"size"`
}

type Release struct {
    Name string `json:"name"`
    TagName string `json:"tag_name"`
    CreatedAt string `json:"created_at"`
    PublishedAt string `json:"published_at"`
    Assets []Asset `json:"assets"`
}

func releasesUrl(owner string, name string) string {
    return fmt.Sprintf("https://api.github.com/repos/%s/%s/releases", owner, name)
}

func buildRequest(url string, download bool, token string) (*http.Request, error) {
    req, err := http.NewRequest("GET", url, nil)
    if err != nil {
        return nil, err
    }

    if len(token) > 0 {
        req.Header.Add("Authorization", fmt.Sprintf("token %s", token))
    }

	req.Header.Add("User-Agent", "gh-release")

    if !download {
	    req.Header.Add("Accept", "application/vnd.github.v3.text-match+json")
	    req.Header.Add("Accept", "application/vnd.github.moondragon+json")
    } else {
	    req.Header.Add("Accept", "application/octet-stream")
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

func ListReleasesPage(owner string, name string, token string, page int, perPage int) ([]Release, bool, error) {
    url := fmt.Sprintf("%s?page=%d&per_page=%d", releasesUrl(owner, name), page, perPage)

    req, err := buildRequest(url, false, token)
    if err != nil {
        return nil, false, err
    }

    logger.Debug("Getting: %s", url)

    client := http.Client{}
    res, err := client.Do(req)
    if err != nil {
        return nil, false, err
    }
    defer res.Body.Close()

    if res.StatusCode >= 300 {
        return nil, false, fmt.Errorf("Request failed: %d -> %s", res.StatusCode, res.Status)
    }

    body, err := io.ReadAll(res.Body)
    if err != nil {
        return nil, false, err
    }

    releases := []Release{}
    err = json.Unmarshal(body, &releases)
    if err != nil {
        return nil, false, err
    }

    return releases, hasNextPage(res.Header.Get("Link")), nil
}

func Download(asset Asset, token string, onProgress func(read int64, total int64)) ([]byte, error) {
	req, err := buildRequest(asset.Url, true, token)
    if err != nil {
        return nil, err
    }

	client := http.Client{}
	res, err := client.Do(req)
    if err != nil {
        return nil, err
    }
    defer res.Body.Close()

    if res.StatusCode >= 300 {
        return nil, fmt.Errorf("%d => %s", res.StatusCode, res.Status)
    }

    reader := io.Reader(res.Body)
    if onProgress != nil {
        reader = &progressReader{r: res.Body, total: asset.Size, onProgress: onProgress}
    }

    tar, err := io.ReadAll(reader)
    if err != nil {
        return nil, err
    }

    return tar, nil
}

type progressReader struct {
    r io.Reader
    read int64
    total int64
    onProgress func(read int64, total int64)
}

func (p *progressReader) Read(buf []byte) (int, error) {
    n, err := p.r.Read(buf)
    p.read += int64(n)
    p.onProgress(p.read, p.total)
    return n, err
}
