// Package config reads the daemon's YAML configuration file.
package config

import (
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

type Mqtt struct {
	Url   string `yaml:"url"`
	Topic string `yaml:"topic"`
}

type Config struct {
	Logging Logging  `yaml:"logging"`
	Repos   []string `yaml:"repos"`
	Mqtt    Mqtt     `yaml:"mqtt"`
}

// Load reads and validates the configuration file at filename.
func Load(filename string) (*Config, error) {
	buf, err := os.ReadFile(filename)
	if err != nil {
		return nil, err
	}

	c := &Config{Logging: Logging{Level: 3}}
	if err := yaml.Unmarshal(buf, c); err != nil {
		return nil, fmt.Errorf("in file %q: %w", filename, err)
	}

	if c.Mqtt.Url == "" || c.Mqtt.Topic == "" {
		return nil, fmt.Errorf("in file %q: mqtt.url and mqtt.topic are required", filename)
	}
	if len(c.Repos) == 0 {
		return nil, fmt.Errorf("in file %q: repos must list at least one owner/name", filename)
	}

	return c, nil
}
