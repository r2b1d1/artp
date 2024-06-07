package github

import (
    "os"
	"io"
    "fmt"
    "strings"
	"net/http"
	"encoding/json"
    "github.com/r2b1d1/gh-release/logger"
)

type Repo struct {
    Owner string
    Name string
    Url string
}

type Asset struct {
    Name string `json:"name"`
    Url string `json:"url"`
    CreatedAt string `json:"created_at"`
    Size int64 `json:"size"`
}

type Release struct {
    Name string `json:"name"`
    CreatedAt string `json:"created_at"`
    PublishedAt string `json:"published_at"`
    Assets []Asset
}

func getRepoInfo(repo string) Repo {
    str := strings.Split(repo, "/")
    url := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
    return Repo{Owner: str[0], Name: str[1], Url:url}
}

func buildRequest(url string, download bool) (*http.Request, error) {
    token := os.Getenv("GITHUB_TOKEN")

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

func GetReleaseInfo(repo string) (*Release, error) {
    client := http.Client{}

    info := getRepoInfo(repo)

    req, err := buildRequest(info.Url, false)
    if err != nil {
        return nil, err
    }

    logger.Debug("Getting: %s", info.Url)

    res, err := client.Do(req)
    if err != nil {
        return nil, err
    }

    if res.StatusCode >= 300 {
        return nil, fmt.Errorf("Request failed: %d -> %s", res.StatusCode, res.Status)
    }

    body, err := io.ReadAll(res.Body)
    if err != nil {
        return nil, err
    }

    release := &Release{}
    err = json.Unmarshal(body, release)
    if err != nil {
        return nil, err
    }

    return release, nil
}

func Download(asset Asset) ([]byte, error) {
	req, err := buildRequest(asset.Url, true)
    if err != nil {
        return nil, err
    }

	client := http.Client{}
	res, _ := client.Do(req)

    if res.StatusCode >= 300 {
        return nil, fmt.Errorf("%d => %s", res.StatusCode, res.Status);
    }

    tar, err := io.ReadAll(res.Body)
    if err != nil {
        return nil, err
    }

    return tar, nil
}
