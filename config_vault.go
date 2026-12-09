package main

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

var configMagic = []byte("JEKITIK-CONFIG-V1\n")

func configKey(dir string, create bool) ([]byte, error) {
	// New Apps installs mount an independent secret. Legacy installs have
	// a local 0600 key; the complete data volume must still be protected.
	if os.Getenv("JEKITIK_CONFIG_KEY_FILE") != "" {
		secret, e := configuredSecret("JEKITIK_CONFIG_KEY")
		if e != nil || len(secret) < 24 {
			return nil, errors.New("segredo de configuração indisponível")
		}
		key := sha256.Sum256(append([]byte("jekitik-config-v1\x00"), []byte(secret)...))
		return key[:], nil
	}
	path := filepath.Join(dir, "router-config.key")
	if e := privateMode(path, 0600, false); errors.Is(e, os.ErrNotExist) && create {
		key := make([]byte, 32)
		if _, e = rand.Read(key); e != nil {
			return nil, e
		}
		f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e == nil {
			_, e = f.Write(key)
			if e == nil {
				e = f.Sync()
			}
			ce := f.Close()
			if e == nil {
				e = ce
			}
			if e != nil {
				return nil, e
			}
			return key, nil
		}
		if !errors.Is(e, os.ErrExist) {
			return nil, e
		}
	}
	if e := privateMode(path, 0600, false); e != nil {
		return nil, e
	}
	f, e := os.Open(path)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	key, e := io.ReadAll(io.LimitReader(f, 33))
	if e != nil || len(key) != 32 {
		return nil, errors.New("chave de configuração inválida")
	}
	return key, nil
}
func configCipher(dir string, create bool) (cipher.AEAD, error) {
	key, e := configKey(dir, create)
	if e != nil {
		return nil, e
	}
	block, e := aes.NewCipher(key)
	if e != nil {
		return nil, e
	}
	return cipher.NewGCM(block)
}
func encryptConfig(dir string, c onboardingConfig) ([]byte, error) {
	raw, e := json.Marshal(c)
	if e != nil {
		return nil, e
	}
	a, e := configCipher(dir, true)
	if e != nil {
		return nil, e
	}
	nonce := make([]byte, a.NonceSize())
	if _, e = rand.Read(nonce); e != nil {
		return nil, e
	}
	data := append(append([]byte{}, configMagic...), nonce...)
	return a.Seal(data, nonce, raw, configMagic), nil
}
func decryptConfig(dir string, raw []byte) ([]byte, error) {
	// Read-only compatibility for R6. The next successful save is encrypted.
	if !bytes.HasPrefix(raw, configMagic) {
		return raw, nil
	}
	a, e := configCipher(dir, false)
	if e != nil {
		return nil, e
	}
	raw = raw[len(configMagic):]
	if len(raw) < a.NonceSize()+a.Overhead() {
		return nil, errors.New("configuração cifrada inválida")
	}
	result, e := a.Open(nil, raw[:a.NonceSize()], raw[a.NonceSize():], configMagic)
	if e != nil {
		return nil, errors.New("configuração cifrada não autenticada")
	}
	return result, nil
}

func migrateLegacyConfig(dir string, c onboardingConfig) error {
	raw, e := os.ReadFile(filepath.Join(dir, "router-connection.json"))
	if e != nil {
		return e
	}
	if bytes.HasPrefix(raw, configMagic) {
		return nil
	}
	return saveOnboarding(dir, "router-connection.json", c)
}
