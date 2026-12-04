// Command grsd connects to an MQTT broker and, when told about a release of an
// allowed repository, downloads its assets and loads them into Docker.
package main

import (
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/r2b1d1/github-release-service/internal/config"
	"github.com/r2b1d1/github-release-service/internal/docker"
	"github.com/r2b1d1/github-release-service/internal/github"
)

func main() {
	home, _ := os.UserHomeDir()
	confPath := flag.String("config", filepath.Join(home, ".grs", "conf.yaml"), "path to the YAML configuration file")
	flag.Parse()

	conf, err := config.Load(*confPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load config:", err)
		os.Exit(1)
	}

	log := newLogger(conf.Logging)

	allowed := map[string]bool{}
	for _, repo := range conf.Repos {
		if _, _, err := github.ParseRepo(repo); err != nil {
			log.Error("bad entry in repos", "error", err)
			os.Exit(1)
		}
		allowed[strings.ToLower(repo)] = true
	}

	h := &handler{
		log:      log,
		allowed:  allowed,
		token:    os.Getenv("GITHUB_TOKEN"),
		latest:   github.LatestRelease,
		download: github.Download,
		load:     docker.Load,
	}

	clientID, err := randomID()
	if err != nil {
		log.Error("failed to create a client id", "error", err)
		os.Exit(1)
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(conf.Mqtt.Url)
	opts.SetClientID("grs_" + clientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(true)
	opts.SetKeepAlive(60 * time.Second)
	opts.SetProtocolVersion(5)
	opts.OnConnect = func(c mqtt.Client) {
		log.Info("connected", "broker", conf.Mqtt.Url)
		if t := c.Subscribe(conf.Mqtt.Topic, 1, h.onMessage); t.Wait() && t.Error() != nil {
			log.Error("subscribe failed", "error", t.Error())
		}
	}
	opts.OnConnectionLost = func(_ mqtt.Client, err error) {
		log.Error("connection lost", "error", err)
	}

	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	client := mqtt.NewClient(opts)
	if t := client.Connect(); t.Wait() && t.Error() != nil {
		log.Error("failed to connect", "error", t.Error())
		os.Exit(1)
	}

	<-sig
	client.Disconnect(250)
}

func randomID() (string, error) {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// newLogger logs to stderr and, when configured, to a rotating file as well.
// Levels follow the config file: 0-1 error, 2 warning, 3 info, 4 debug.
func newLogger(conf config.Logging) *slog.Logger {
	level := slog.LevelInfo
	switch {
	case conf.Level <= 1:
		level = slog.LevelError
	case conf.Level == 2:
		level = slog.LevelWarn
	case conf.Level >= 4:
		level = slog.LevelDebug
	}

	var out io.Writer = os.Stderr
	if conf.File != "" {
		out = io.MultiWriter(os.Stderr, &lumberjack.Logger{
			Filename:   conf.File,
			MaxSize:    conf.MaxSize,
			MaxBackups: conf.MaxBackups,
			MaxAge:     conf.MaxAge,
			Compress:   conf.Compress,
		})
	}

	return slog.New(slog.NewTextHandler(out, &slog.HandlerOptions{Level: level}))
}
