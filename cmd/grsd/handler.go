package main

import (
	"encoding/json"
	"log/slog"
	"strings"

	mqtt "github.com/eclipse/paho.mqtt.golang"

	"github.com/r2b1d1/github-release-service/internal/github"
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
	allowed map[string]bool // lower-cased "owner/name"
	token   string

	latest   func(owner string, name string, token string) (*github.Release, error)
	download func(asset github.Asset, token string, onProgress func(read int64, total int64)) ([]byte, error)
	load     func(tar []byte) error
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

	if !h.allowed[strings.ToLower(m.Repo)] {
		h.log.Warn("ignoring repository that is not in the allow list", "repo", m.Repo)
		return
	}

	owner, name, err := github.ParseRepo(m.Repo)
	if err != nil {
		h.log.Error("bad repository in message", "error", err)
		return
	}

	release, err := h.latest(owner, name, h.token)
	if err != nil {
		h.log.Error("failed to get release info", "repo", m.Repo, "error", err)
		return
	}
	h.log.Info("found release", "repo", m.Repo, "release", release.Name, "published", release.PublishedAt, "assets", len(release.Assets))

	for _, asset := range release.Assets {
		h.log.Info("downloading", "asset", asset.Name, "bytes", asset.Size)
		tar, err := h.download(asset, h.token, nil)
		if err != nil {
			h.log.Error("download failed", "asset", asset.Name, "error", err)
			continue
		}
		if err := h.load(tar); err != nil {
			h.log.Error("loading into docker failed", "asset", asset.Name, "error", err)
			continue
		}
		h.log.Info("image loaded", "asset", asset.Name)
	}
}
