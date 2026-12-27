// Command artpd connects to an MQTT broker and, when told about a release of an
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
	"runtime"
	"strings"
	"syscall"
	"time"

	mqtt "github.com/eclipse/paho.mqtt.golang"
	"gopkg.in/natefinch/lumberjack.v2"

	"github.com/r2b1d1/artp/internal/config"
	"github.com/r2b1d1/artp/internal/docker"
	"github.com/r2b1d1/artp/internal/github"
	"github.com/r2b1d1/artp/internal/version"
)

func main() {
	home, _ := os.UserHomeDir()
	confPath := flag.String("config", filepath.Join(home, ".artp", "conf.yaml"), "path to the YAML configuration file")
	healthFile := flag.String("health-file", filepath.Join(os.TempDir(), "artpd.healthy"), "marker file that exists while the daemon is connected and subscribed")
	healthcheck := flag.Bool("healthcheck", false, "exit 0 if a running daemon is healthy, 1 otherwise, then quit")
	showVersion := flag.Bool("version", false, "print the version and quit")
	flag.Parse()

	if *showVersion {
		fmt.Println("artpd", version.String())
		return
	}

	if *healthcheck {
		if err := checkHealth(*healthFile); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}

	conf, err := config.Load(*confPath)
	if err != nil {
		fmt.Fprintln(os.Stderr, "failed to load config:", err)
		os.Exit(1)
	}

	log := newLogger(conf.Logging)
	log.Info("starting", "version", version.String())

	host := docker.Platform{OS: runtime.GOOS, Arch: runtime.GOARCH}
	allowed := map[string]*policy{}
	for _, repo := range conf.Repos {
		if _, _, err := github.ParseRepo(repo.Name); err != nil {
			log.Error("bad entry in repos", "error", err)
			os.Exit(1)
		}
		pol, err := newPolicy(repo, host)
		if err != nil {
			log.Error("bad filter in repos", "repo", repo.Name, "error", err)
			os.Exit(1)
		}
		allowed[strings.ToLower(repo.Name)] = pol
		log.Info("watching", "repo", repo.Name, "platform", pol.String())
	}

	h := &handler{
		log:      log,
		allowed:  allowed,
		token:    os.Getenv("GITHUB_TOKEN"),
		latest:   github.LatestRelease,
		list:     github.ListReleasesPage,
		download: github.Download,
		inspect:  docker.Platforms,
		load:     docker.LoadFor,
	}

	clientID, err := randomID()
	if err != nil {
		log.Error("failed to create a client id", "error", err)
		os.Exit(1)
	}

	opts := mqtt.NewClientOptions()
	opts.AddBroker(conf.Mqtt.Url)

	if conf.Mqtt.UsesTLS() {
		tlsCfg, err := buildTLS(conf.Mqtt.TLS)
		if err != nil {
			log.Error("invalid TLS settings", "error", err)
			os.Exit(1)
		}
		opts.SetTLSConfig(tlsCfg)
		if conf.Mqtt.TLS.InsecureSkipVerify {
			log.Warn("mqtt.tls.insecureSkipVerify is on: the broker's identity is NOT verified")
		}
	} else {
		log.Warn("the broker connection is not encrypted", "url", conf.Mqtt.Url)
	}

	if conf.Mqtt.Username != "" {
		password, err := brokerPassword(conf.Mqtt)
		if err != nil {
			log.Error("cannot read the MQTT password", "error", err)
			os.Exit(1)
		}
		if password == "" {
			log.Warn("mqtt.username is set but no password was given", "passwordFile", conf.Mqtt.PasswordFile, "env", passwordEnv)
		}
		opts.SetUsername(conf.Mqtt.Username)
		opts.SetPassword(password)
	}
	opts.SetClientID("artp_" + clientID)
	opts.SetCleanSession(true)
	opts.SetAutoReconnect(true)
	opts.SetKeepAlive(60 * time.Second)
	opts.OnConnect = func(c mqtt.Client) {
		log.Info("connected", "broker", conf.Mqtt.Url)
		if t := c.Subscribe(conf.Mqtt.Topic, 1, h.onMessage); t.Wait() && t.Error() != nil {
			log.Error("subscribe failed", "error", t.Error())
			setHealth(log, *healthFile, false)
			return
		}
		setHealth(log, *healthFile, true)
	}
	opts.OnConnectionLost = func(_ mqtt.Client, err error) {
		log.Error("connection lost", "error", err)
		setHealth(log, *healthFile, false)
	}

	setHealth(log, *healthFile, false) // never report a stale "healthy" from an earlier run

	sig := make(chan os.Signal, 2)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	client := mqtt.NewClient(opts)
	if t := client.Connect(); t.Wait() && t.Error() != nil {
		log.Error("failed to connect", "error", t.Error())
		os.Exit(1)
	}

	<-sig
	setHealth(log, *healthFile, false)
	client.Disconnect(250)
}

func setHealth(log *slog.Logger, path string, healthy bool) {
	if err := setHealthy(path, healthy); err != nil {
		log.Warn("could not update the health marker", "path", path, "error", err)
	}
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
