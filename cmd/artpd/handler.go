package main

import (
	"encoding/json"
	"log/slog"
	"strings"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/r2b1d1/artp/internal/docker"
	"github.com/r2b1d1/artp/internal/github"
)

// maxMessageSize bounds what we are willing to parse from the broker.
const maxMessageSize = 4096

type message struct {
	Repo string `json:"repo"`
}

// handler reacts to broker messages. The GitHub and Docker calls are fields so
// tests can replace them.
type handler struct {
	log     *slog.Logger
	allowed map[string]*policy // by lower-cased "owner/name"
	token   string

	latest   func(owner string, name string, token string) (*github.Release, error)
	list     func(owner string, name string, token string, page int, perPage int) ([]github.Release, bool, error)
	download func(asset github.Asset, token string, onProgress func(read int64, total int64)) ([]byte, error)
	inspect  func(tar []byte) ([]docker.Platform, error)
	load     func(tar []byte, only *docker.Platform) error
}

func (h *handler) onMessage(_ mqtt.Client, msg mqtt.Message) {
	h.handle(msg.Topic(), msg.Payload())
}

func (h *handler) handle(topic string, payload []byte) {
	if len(payload) > maxMessageSize {
		h.log.Warn("ignoring oversized message", "topic", topic, "bytes", len(payload))
		return
	}

	var m message
	if err := json.Unmarshal(payload, &m); err != nil {
		h.log.Error("failed to read message", "topic", topic, "error", err)
		return
	}

	pol := h.allowed[strings.ToLower(m.Repo)]
	if pol == nil {
		h.log.Warn("ignoring repository that is not in the allow list", "repo", m.Repo)
		return
	}

	owner, name, err := github.ParseRepo(m.Repo)
	if err != nil {
		h.log.Error("bad repository in message", "error", err)
		return
	}

	release, err := h.release(owner, name, pol)
	if err != nil {
		h.log.Error("failed to get release info", "repo", m.Repo, "error", err)
		return
	}
	if release == nil {
		h.log.Warn("no release matches the repository's filters", "repo", m.Repo)
		return
	}

	assets := pol.selectAssets(release.Assets)
	h.log.Info("found release", "repo", m.Repo, "release", release.Name, "tag", release.TagName, "published", release.PublishedAt, "matching", len(assets), "total", len(release.Assets))
	if len(assets) == 0 {
		h.log.Warn("no asset matches the repository's filters", "repo", m.Repo, "tag", release.TagName)
		return
	}

	for _, asset := range assets {
		h.loadAsset(asset, pol)
	}
}

// release finds the release to load: GitHub's latest one, or the newest that
// passes the repository's tag and prerelease filters.
func (h *handler) release(owner string, name string, pol *policy) (*github.Release, error) {
	if !pol.needsList() {
		return h.latest(owner, name, h.token)
	}
	releases, _, err := h.list(owner, name, h.token, 1, releasesToScan)
	if err != nil {
		return nil, err
	}
	return pol.pick(releases), nil
}

func (h *handler) loadAsset(asset github.Asset, pol *policy) {
	h.log.Info("downloading", "asset", asset.Name, "bytes", asset.Size)
	tar, err := h.download(asset, h.token, nil)
	if err != nil {
		h.log.Error("download failed", "asset", asset.Name, "error", err)
		return
	}

	var only *docker.Platform
	if pol.platform != nil {
		found, err := h.inspect(tar)
		if err != nil {
			h.log.Error("cannot read the image to check its platform; set platform: any for this repo to load it unchecked", "asset", asset.Name, "error", err)
			return
		}
		switch {
		case len(found) == 0:
			h.log.Warn("the image does not say which platform it is for, loading it anyway", "asset", asset.Name, "wanted", pol.platform.String())
		case !hasPlatform(found, *pol.platform):
			h.log.Warn("skipping image for another platform", "asset", asset.Name, "has", platformList(found), "wanted", pol.platform.String())
			return
		case len(found) > 1:
			only = pol.platform // a multi-platform tarball: have the engine unpack just the wanted platform
		}
	}

	if err := h.load(tar, only); err != nil {
		h.log.Error("loading into docker failed", "asset", asset.Name, "error", err)
		return
	}
	h.log.Info("image loaded", "asset", asset.Name)
}

func hasPlatform(list []docker.Platform, want docker.Platform) bool {
	for _, p := range list {
		if p == want {
			return true
		}
	}
	return false
}

func platformList(list []docker.Platform) string {
	names := make([]string, len(list))
	for i, p := range list {
		names[i] = p.String()
	}
	return strings.Join(names, ",")
}
