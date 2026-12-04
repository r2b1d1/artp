package config

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"
)

// TLS holds the transport security settings for the broker connection. They
// apply only to TLS URLs (mqtts://, ssl://, tls://, wss://, ...).
type TLS struct {
	CAFile             string `yaml:"caFile"`             // extra trusted CA bundle (PEM); the system roots are used if empty
	CertFile           string `yaml:"certFile"`           // client certificate for mutual TLS (PEM)
	KeyFile            string `yaml:"keyFile"`            // private key of the client certificate (PEM)
	ServerName         string `yaml:"serverName"`         // name to verify the broker certificate against, if not the URL host
	MinVersion         string `yaml:"minVersion"`         // "1.2" (default) or "1.3"
	InsecureSkipVerify bool   `yaml:"insecureSkipVerify"` // do NOT verify the broker certificate; testing only
}

// Mqtt describes the broker connection.
type Mqtt struct {
	Url          string `yaml:"url"`
	Topic        string `yaml:"topic"`
	Username     string `yaml:"username"`
	PasswordFile string `yaml:"passwordFile"` // file holding the password; ARTP_MQTT_PASSWORD is used if empty
	TLS          TLS    `yaml:"tls"`
}

var (
	tlsSchemes   = map[string]bool{"ssl": true, "tls": true, "mqtts": true, "mqtt+ssl": true, "tcps": true, "wss": true}
	plainSchemes = map[string]bool{"tcp": true, "mqtt": true, "ws": true}
)

// UsesTLS reports whether the broker URL asks for an encrypted connection.
func (m Mqtt) UsesTLS() bool {
	u, err := url.Parse(m.Url)
	return err == nil && tlsSchemes[strings.ToLower(u.Scheme)]
}

// isSet reports whether any TLS option was set.
func (t TLS) isSet() bool {
	return t != TLS{}
}

// Validate checks the settings for mistakes, and refuses combinations that
// would send credentials over an unencrypted connection to a remote broker.
func (m Mqtt) Validate() error {
	if m.Url == "" || m.Topic == "" {
		return errors.New("mqtt.url and mqtt.topic are required")
	}

	u, err := url.Parse(m.Url)
	if err != nil || u.Host == "" {
		return fmt.Errorf("mqtt.url %q is not a valid URL like mqtts://host:8883", m.Url)
	}
	scheme := strings.ToLower(u.Scheme)
	if !tlsSchemes[scheme] && !plainSchemes[scheme] {
		return fmt.Errorf("mqtt.url scheme %q is not supported (use mqtts://, ssl://, tls://, wss://, tcp://, mqtt:// or ws://)", u.Scheme)
	}

	if m.TLS.isSet() && !tlsSchemes[scheme] {
		return errors.New("mqtt.tls settings need an encrypted URL such as mqtts://host:8883")
	}
	if (m.TLS.CertFile == "") != (m.TLS.KeyFile == "") {
		return errors.New("mqtt.tls.certFile and mqtt.tls.keyFile must be set together")
	}
	switch m.TLS.MinVersion {
	case "", "1.2", "1.3":
	default:
		return fmt.Errorf("mqtt.tls.minVersion %q must be \"1.2\" or \"1.3\"", m.TLS.MinVersion)
	}

	if m.Username == "" && m.PasswordFile != "" {
		return errors.New("mqtt.passwordFile needs mqtt.username")
	}
	if m.Username != "" && !tlsSchemes[scheme] && !isLoopback(u.Hostname()) {
		return errors.New("mqtt.username would be sent unencrypted; use an encrypted URL such as mqtts://host:8883")
	}

	return nil
}

func isLoopback(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
