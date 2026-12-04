package main

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/r2b1d1/artp/internal/config"
)

const (
	passwordEnv     = "ARTP_MQTT_PASSWORD"
	maxPasswordSize = 4096
)

// buildTLS turns the TLS settings into a client configuration. Certificate and
// host name verification are on unless the config explicitly turns them off.
func buildTLS(c config.TLS) (*tls.Config, error) {
	cfg := &tls.Config{
		MinVersion:         tls.VersionTLS12,
		ServerName:         c.ServerName,
		InsecureSkipVerify: c.InsecureSkipVerify, // #nosec G402 -- opt-in, warned about at startup
	}
	if c.MinVersion == "1.3" {
		cfg.MinVersion = tls.VersionTLS13
	}

	if c.CAFile != "" {
		pem, err := os.ReadFile(c.CAFile)
		if err != nil {
			return nil, fmt.Errorf("reading mqtt.tls.caFile: %w", err)
		}
		// extend the system roots rather than replacing them, so a private CA
		// can be added without losing public ones
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, errors.New("mqtt.tls.caFile contains no PEM certificates")
		}
		cfg.RootCAs = pool
	}

	if c.CertFile != "" {
		cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
		if err != nil {
			return nil, fmt.Errorf("loading mqtt.tls.certFile/keyFile: %w", err)
		}
		cfg.Certificates = []tls.Certificate{cert}
	}

	return cfg, nil
}

// brokerPassword returns the MQTT password from the configured file, or from
// the environment. It is never read from the config file itself.
func brokerPassword(m config.Mqtt) (string, error) {
	if m.Username == "" {
		return "", nil
	}

	if m.PasswordFile == "" {
		return os.Getenv(passwordEnv), nil
	}

	f, err := os.Open(m.PasswordFile)
	if err != nil {
		return "", fmt.Errorf("reading mqtt.passwordFile: %w", err)
	}
	defer f.Close()

	b, err := io.ReadAll(io.LimitReader(f, maxPasswordSize+1))
	if err != nil {
		return "", fmt.Errorf("reading mqtt.passwordFile: %w", err)
	}
	if len(b) > maxPasswordSize {
		return "", errors.New("mqtt.passwordFile is too large to be a password")
	}

	// a trailing newline from `echo` or an editor is not part of the password
	return strings.TrimRight(string(b), "\r\n"), nil
}
