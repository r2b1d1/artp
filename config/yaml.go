package config

import (
    "fmt"
    "os"
    "gopkg.in/yaml.v3"
)

type Logging struct {
    Level int `yaml:"level"`
    File string `yaml:"file"`
    MaxSize int `yaml:"maxSize"`
    MaxBackups int `yaml:"maxBackups"`
    MaxAge int `yaml:"maxAge"`
    Compress bool `yaml:"compress"`
}

type Mqtt struct {
    Url string `yaml:"url"`
    Topic string `yaml:"topic"`
}

type Config struct {
    Logging Logging
    Repos []string `yaml:"repos"`
    Mqtt Mqtt
}

func (c *Config) ParseConfig(filename string) error {
    if _, err := os.Stat(filename); err != nil {
        return fmt.Errorf("%s Doesn't exist\n", filename);
    }

    buf, err := os.ReadFile(filename)
    if err != nil {
        return err
    }

    err = yaml.Unmarshal(buf, c)
    if err != nil {
        return fmt.Errorf("in file %q: %w", filename, err)
    }

    return nil
}
