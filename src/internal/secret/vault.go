package secret

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"

	"github.com/zalando/go-keyring"
)

const (
	keyringService = "sld"
	keyringUser    = "master-key"
)

// Vault encrypts secrets at rest with AES-256-GCM.
type Vault struct {
	key []byte
}

// Load loads the master key from the OS keyring, falling back to a 0600 file
// in the per-user config directory on headless systems where Secret Service is
// unavailable.
func Load() (*Vault, error) {
	if encoded, err := keyring.Get(keyringService, keyringUser); err == nil && encoded != "" {
		key, err := base64.StdEncoding.DecodeString(encoded)
		if err == nil && len(key) == 32 {
			return &Vault{key: key}, nil
		}
	}

	keyPath, err := keyFile()
	if err != nil {
		return nil, err
	}
	if data, err := os.ReadFile(keyPath); err == nil && len(data) == 32 {
		return &Vault{key: data}, nil
	}

	key := make([]byte, 32)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	encoded := base64.StdEncoding.EncodeToString(key)
	if err := keyring.Set(keyringService, keyringUser, encoded); err == nil {
		return &Vault{key: key}, nil
	}
	if err := os.MkdirAll(filepath.Dir(keyPath), 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(keyPath, key, 0o600); err != nil {
		return nil, err
	}
	return &Vault{key: key}, nil
}

func keyFile() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "SLD", "master.key"), nil
}

// Encrypt returns a versioned base64 payload.
func (v *Vault) Encrypt(plain string) (string, error) {
	if plain == "" {
		return "", nil
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}
	out := gcm.Seal(nonce, nonce, []byte(plain), nil)
	return "v1:" + base64.StdEncoding.EncodeToString(out), nil
}

// Decrypt accepts a payload produced by Encrypt.
func (v *Vault) Decrypt(encoded string) (string, error) {
	if encoded == "" {
		return "", nil
	}
	if len(encoded) < 3 || encoded[:3] != "v1:" {
		return "", errors.New("unsupported secret format")
	}
	data, err := base64.StdEncoding.DecodeString(encoded[3:])
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(v.key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	if len(data) < gcm.NonceSize() {
		return "", errors.New("secret is truncated")
	}
	nonce, ciphertext := data[:gcm.NonceSize()], data[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}
