// Package config reads the daemon's YAML configuration file.
package config

import (
	"bytes"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

type Logging struct {
	Level      int    `yaml:"level"` // 0 (critical) .. 4 (debug)
	File       string `yaml:"file"`
	MaxSize    int    `yaml:"maxSize"`
	MaxBackups int    `yaml:"maxBackups"`
	MaxAge     int    `yaml:"maxAge"`
	Compress   bool   `yaml:"compress"`
}

type Config struct {
	Logging Logging `yaml:"logging"`
	Repos   []Repo  `yaml:"repos"`
	Mqtt    Mqtt    `yaml:"mqtt"`
}

// Load reads and validates the configuration file at filename.
func Load(filename string) (*Config, error) {
	buf, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	// unknown keys are errors, so a typo in a security setting can't be
	// silently ignored
	c := &Config{Logging: Logging{Level: 3}}
	dec := yaml.NewDecoder(bytes.NewReader(buf))
	dec.KnownFields(true)
	if err := dec.Decode(c); err != nil {
		return nil, fmt.Errorf("in file %q: %w", filename, err)
	}

	if err := c.Mqtt.Validate(); err != nil {
		return nil, fmt.Errorf("in file %q: %w", filename, err)
	}
	if len(c.Repos) == 0 {
		return nil, fmt.Errorf("in file %q: repos must list at least one owner/name", filename)
	}
	if err := validateRepos(c.Repos); err != nil {
		return nil, fmt.Errorf("in file %q: %w", filename, err)
	}

	return c, nil
}
