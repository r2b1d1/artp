// Package docker loads image tarballs into the local Docker engine.
package docker

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"

	"github.com/docker/docker/client"
)

type jsonMessage struct {
	Error string `json:"error"`
}

// Load runs the equivalent of `docker load` on an image tarball.
func Load(tar []byte) error {
	c, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}
	defer c.Close()

	res, err := c.ImageLoad(context.Background(), bytes.NewReader(tar), client.ImageLoadWithQuiet(true))
	if err != nil {
		return err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return err
	}

	return checkLoadResponse(body)
}

// checkLoadResponse returns the first error reported in the engine's response.
// The engine streams one JSON message per line; any of them may carry an error.
func checkLoadResponse(body []byte) error {
	for _, line := range bytes.Split(body, []byte("\n")) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		message := jsonMessage{}
		if err := json.Unmarshal(line, &message); err != nil {
			return err
		}
		if message.Error != "" {
			return errors.New(message.Error)
		}
	}

	return nil
}
