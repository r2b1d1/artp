package config

import (
	"strings"
	"testing"
)

func TestMqttValidate(t *testing.T) {
	ok := Mqtt{Url: "mqtts://broker.example.com:8883", Topic: "t"}

	cases := []struct {
		name    string
		mutate  func(m *Mqtt)
		wantErr string // substring; empty means valid
	}{
		{"tls url", func(m *Mqtt) {}, ""},
		{"plain url without credentials", func(m *Mqtt) { m.Url = "tcp://broker:1883" }, ""},
		{"credentials over tls", func(m *Mqtt) { m.Username = "u"; m.PasswordFile = "/p" }, ""},
		{"credentials over plain loopback", func(m *Mqtt) { m.Url = "tcp://127.0.0.1:1883"; m.Username = "u" }, ""},
		{"credentials over plain localhost", func(m *Mqtt) { m.Url = "mqtt://localhost:1883"; m.Username = "u" }, ""},
		{"credentials over plain remote", func(m *Mqtt) { m.Url = "tcp://broker:1883"; m.Username = "u" }, "unencrypted"},
		{"credentials over plain websocket", func(m *Mqtt) { m.Url = "ws://broker/mqtt"; m.Username = "u" }, "unencrypted"},
		{"credentials over wss", func(m *Mqtt) { m.Url = "wss://broker/mqtt"; m.Username = "u" }, ""},
		{"password file without username", func(m *Mqtt) { m.PasswordFile = "/p" }, "needs mqtt.username"},
		{"tls options on a plain url", func(m *Mqtt) { m.Url = "tcp://broker:1883"; m.TLS.CAFile = "/ca" }, "encrypted URL"},
		{"cert without key", func(m *Mqtt) { m.TLS.CertFile = "/c" }, "together"},
		{"key without cert", func(m *Mqtt) { m.TLS.KeyFile = "/k" }, "together"},
		{"client certificate pair", func(m *Mqtt) { m.TLS.CertFile = "/c"; m.TLS.KeyFile = "/k" }, ""},
		{"min version 1.3", func(m *Mqtt) { m.TLS.MinVersion = "1.3" }, ""},
		{"min version 1.0", func(m *Mqtt) { m.TLS.MinVersion = "1.0" }, "minVersion"},
		{"unknown scheme", func(m *Mqtt) { m.Url = "ftp://broker" }, "not supported"},
		{"not a url", func(m *Mqtt) { m.Url = "broker:1883" }, "valid URL"},
		{"no host", func(m *Mqtt) { m.Url = "mqtts://" }, "valid URL"},
		{"missing topic", func(m *Mqtt) { m.Topic = "" }, "required"},
	}

	for _, c := range cases {
		m := ok
		c.mutate(&m)
		err := m.Validate()
		switch {
		case c.wantErr == "" && err != nil:
			t.Errorf("%s: unexpected error %v", c.name, err)
		case c.wantErr != "" && (err == nil || !strings.Contains(err.Error(), c.wantErr)):
			t.Errorf("%s: got %v, want an error containing %q", c.name, err, c.wantErr)
		}
	}
}

func TestUsesTLS(t *testing.T) {
	for url, want := range map[string]bool{
		"mqtts://h:8883": true, "ssl://h:8883": true, "tls://h": true, "wss://h/mqtt": true, "MQTTS://h": true,
		"tcp://h:1883": false, "mqtt://h": false, "ws://h": false,
	} {
		if got := (Mqtt{Url: url}).UsesTLS(); got != want {
			t.Errorf("UsesTLS(%q) = %v, want %v", url, got, want)
		}
	}
}

func TestLoadRejectsUnknownKeys(t *testing.T) {
	// a misspelled security option must not be silently ignored
	bad := "repos: [a/b]\nmqtt:\n  url: mqtts://x:8883\n  topic: t\n  tls:\n    insecureSkipVerfy: true\n"
	if _, err := Load(write(t, bad)); err == nil {
		t.Fatal("accepted an unknown key")
	}
}

func TestLoadParsesSecuritySettings(t *testing.T) {
	good := `repos: [a/b]
mqtt:
  url: mqtts://x:8883
  topic: t
  username: bot
  passwordFile: /run/secrets/p
  tls:
    caFile: /ca.pem
    certFile: /c.pem
    keyFile: /k.pem
    serverName: broker.internal
    minVersion: "1.3"
`
	c, err := Load(write(t, good))
	if err != nil {
		t.Fatal(err)
	}
	m := c.Mqtt
	if m.Username != "bot" || m.PasswordFile != "/run/secrets/p" || m.TLS.CAFile != "/ca.pem" ||
		m.TLS.CertFile != "/c.pem" || m.TLS.KeyFile != "/k.pem" || m.TLS.ServerName != "broker.internal" || m.TLS.MinVersion != "1.3" {
		t.Fatalf("got %+v", m)
	}
}
