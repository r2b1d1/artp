package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/r2b1d1/artp/internal/config"
)

// writeCert writes a self-signed certificate and its key as PEM files.
func writeCert(t *testing.T, dir string) (certPath string, keyPath string) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "test"},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		IsCA:                  true,
		BasicConstraintsValid: true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalECPrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certPath = filepath.Join(dir, "cert.pem")
	keyPath = filepath.Join(dir, "key.pem")
	if err := os.WriteFile(certPath, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(keyPath, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: keyDER}), 0600); err != nil {
		t.Fatal(err)
	}
	return certPath, keyPath
}

func TestBuildTLSDefaultsAreSecure(t *testing.T) {
	cfg, err := buildTLS(config.TLS{})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InsecureSkipVerify {
		t.Fatal("verification must be on by default")
	}
	if cfg.MinVersion != tls.VersionTLS12 {
		t.Fatalf("MinVersion = %x, want TLS 1.2", cfg.MinVersion)
	}
	if cfg.RootCAs != nil || len(cfg.Certificates) != 0 {
		t.Fatal("expected system roots and no client certificate by default")
	}
}

func TestBuildTLSOptions(t *testing.T) {
	dir := t.TempDir()
	cert, key := writeCert(t, dir)

	cfg, err := buildTLS(config.TLS{CAFile: cert, CertFile: cert, KeyFile: key, ServerName: "broker.internal", MinVersion: "1.3"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.MinVersion != tls.VersionTLS13 || cfg.ServerName != "broker.internal" {
		t.Fatalf("got %+v", cfg)
	}
	if cfg.RootCAs == nil || len(cfg.Certificates) != 1 {
		t.Fatal("expected a CA pool and a client certificate")
	}

	insecure, err := buildTLS(config.TLS{InsecureSkipVerify: true})
	if err != nil || !insecure.InsecureSkipVerify {
		t.Fatalf("explicit opt-out not honoured: %v", err)
	}
}

func TestBuildTLSErrors(t *testing.T) {
	dir := t.TempDir()
	cert, key := writeCert(t, dir)
	junk := filepath.Join(dir, "junk.pem")
	os.WriteFile(junk, []byte("not pem"), 0600)

	for name, c := range map[string]config.TLS{
		"missing CA":       {CAFile: filepath.Join(dir, "nope.pem")},
		"CA without certs": {CAFile: junk},
		"missing key":      {CertFile: cert, KeyFile: filepath.Join(dir, "nope.pem")},
		"mismatched pair":  {CertFile: cert, KeyFile: junk},
	} {
		if _, err := buildTLS(c); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	_ = key
}

func TestBrokerPassword(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "pw")
	os.WriteFile(file, []byte("s3cret\n"), 0600)

	got, err := brokerPassword(config.Mqtt{Username: "u", PasswordFile: file})
	if err != nil || got != "s3cret" {
		t.Fatalf("got %q, %v; want the password without its newline", got, err)
	}

	t.Setenv(passwordEnv, "from-env")
	got, _ = brokerPassword(config.Mqtt{Username: "u"})
	if got != "from-env" {
		t.Fatalf("got %q, want the environment value", got)
	}

	// the file wins over the environment
	got, _ = brokerPassword(config.Mqtt{Username: "u", PasswordFile: file})
	if got != "s3cret" {
		t.Fatalf("got %q, want the file value", got)
	}

	// no username: no password is looked up at all
	got, _ = brokerPassword(config.Mqtt{})
	if got != "" {
		t.Fatalf("got %q, want empty without a username", got)
	}

	if _, err := brokerPassword(config.Mqtt{Username: "u", PasswordFile: filepath.Join(dir, "missing")}); err == nil {
		t.Fatal("expected an error for a missing password file")
	}

	big := filepath.Join(dir, "big")
	os.WriteFile(big, []byte(strings.Repeat("x", maxPasswordSize+1)), 0600)
	if _, err := brokerPassword(config.Mqtt{Username: "u", PasswordFile: big}); err == nil {
		t.Fatal("expected an error for an oversized password file")
	}
}
