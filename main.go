package main

import (
    "os"
    "os/signal"
    "syscall"
    "path"
    "fmt"
    "time"
	"encoding/json"
    "crypto/rand"
	"encoding/base64"
    mqtt "github.com/eclipse/paho.mqtt.golang"
    "github.com/r2b1d1/gh-release/config"
    "github.com/r2b1d1/gh-release/logger"
    "github.com/r2b1d1/gh-release/github"
    "github.com/r2b1d1/gh-release/docker"
)

type Message struct {
    Repo string `json:"repo"`
}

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

func generateRandomString(length int) string {
	b := make([]byte, length)
	_, err := rand.Read(b)
	if err != nil {
		panic(err)
	}
	r := base64.StdEncoding.EncodeToString(b)
	return r[:len(r)-2]
}

func onReceived(repos []string) mqtt.MessageHandler {
    return func (client mqtt.Client, msg mqtt.Message) {
        logger.Info("Received message: %s from topic: %s", msg.Payload(), msg.Topic())
        message := &Message{}
        err := json.Unmarshal(msg.Payload(), message)
        if err != nil {
            logger.Error("Failed to read json: %s", err)
            return
        }
        for _, repo := range repos {
            if repo == message.Repo {
                release, err := github.GetReleaseInfo(message.Repo)
                if err != nil {
                    logger.Error("Failed to get release info for %s: %s", message.Repo, err)
                    continue
                }
                logger.Info("%s => Found: %s, created: %s, published: %s, assests: %d",
                    message.Repo, release.Name, release.CreatedAt, release.PublishedAt,
                    len(release.Assets))
                if len(release.Assets) > 0 {
                    for _, asset := range release.Assets {
                        logger.Info("Dowloading => %s, created: %s, %s", asset.Name,
                            asset.CreatedAt, bytesToSI(asset.Size))
                        tar, err := github.Download(asset)
                        if err != nil {
                            logger.Error("Failed to download %s: %s", asset.Name, err)
                            continue
                        }
                        logger.Info("Loading %s to docker", asset.Name)
                        err = docker.Load(tar)
                        if err != nil {
                            logger.Error("Failed to load %s to docker: %s", asset.Name, err)
                            continue
                        }
                        logger.Info("Image loaded")
                    }
                }
            }
        }
    }
}

func onConnect(topic string, repos []string) mqtt.OnConnectHandler {
    return func (client mqtt.Client) {
        logger.Info("Connected")
        token := client.Subscribe(topic, 1, onReceived(repos))
        if token.Wait() && token.Error() != nil {
	        logger.Error("%s", token.Error())
	    }
    }
}

func onConnectLost(client mqtt.Client, err error) {
    logger.Error("Connection lost: %s", err)
}

func main() {
    home, err := os.UserHomeDir()
    if err != nil {
        logger.Error("Failed to get user home dir: %s", err.Error())
        return
    }

    conf := config.Config{}
    err = conf.ParseConfig(path.Join(home, "/.grs/conf.yaml"))
    if err != nil {
        logger.Error("Failed to load config file: %s", err)
        return
    }

    logger.Setup(conf.Logging)

    sig := make(chan os.Signal, 2)
    signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

    opts := mqtt.NewClientOptions()
    opts.AddBroker(conf.Mqtt.Url)
    opts.SetClientID("grs_" + generateRandomString(10))
    opts.SetCleanSession(true)
    opts.SetAutoReconnect(true)
    opts.SetKeepAlive(time.Duration(60))
    opts.SetProtocolVersion(5)
    opts.OnConnect = onConnect(conf.Mqtt.Topic, conf.Repos)
    opts.OnConnectionLost = onConnectLost

    client := mqtt.NewClient(opts)
    if token := client.Connect(); token.Wait() && token.Error() != nil {
        logger.Critical("Failed to connect: %s", token.Error())
    } else {
        logger.Info("Connecting ...")
    }
    <-sig
    client.Disconnect(250)
}
