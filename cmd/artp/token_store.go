package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"

	"golang.org/x/crypto/argon2"
)

const (
	tokenSaltSize = 16
	tokenKeySize  = 32
)

func tokenFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".artp", "token.enc"), nil
}

func tokenFileExists() bool {
	path, err := tokenFilePath()
	if err != nil {
		return false
	}
	_, err = os.Stat(path)
	return err == nil
}

func deriveTokenKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, tokenKeySize)
}

func saveToken(token string, password string) error {
	path, err := tokenFilePath()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}

	salt := make([]byte, tokenSaltSize)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return err
	}

	gcm, err := newTokenGCM(password, salt)
	if err != nil {
		return err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return err
	}

	sealed := gcm.Seal(nonce, nonce, []byte(token), nil)

	data := append(salt, sealed...)
	return os.WriteFile(path, data, 0600)
}

func loadToken(password string) (string, error) {
	path, err := tokenFilePath()
	if err != nil {
		return "", err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	if len(data) < tokenSaltSize {
		return "", errors.New("corrupted token file")
	}
	salt, sealed := data[:tokenSaltSize], data[tokenSaltSize:]

	gcm, err := newTokenGCM(password, salt)
	if err != nil {
		return "", err
	}
	if len(sealed) < gcm.NonceSize() {
		return "", errors.New("corrupted token file")
	}
	nonce, ciphertext := sealed[:gcm.NonceSize()], sealed[gcm.NonceSize():]

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", errors.New("incorrect password or corrupted token file")
	}
	return string(plaintext), nil
}

func newTokenGCM(password string, salt []byte) (cipher.AEAD, error) {
	key := deriveTokenKey(password, salt)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}
