package main

import (
	"errors"
	"fmt"
	"os"
)

// The daemon has no listening port, so its health is a marker file: present
// while it is connected to the broker and subscribed, absent otherwise.
// `artpd -healthcheck` reports on it with its exit status (used by the Docker
// HEALTHCHECK).

func setHealthy(path string, healthy bool) error {
	if !healthy {
		err := os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	return os.WriteFile(path, nil, 0600)
}

func checkHealth(path string) error {
	if _, err := os.Stat(path); err != nil {
		return fmt.Errorf("not healthy: %w", err)
	}
	return nil
}
