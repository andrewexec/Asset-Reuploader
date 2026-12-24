package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/kartFr/Asset-Reuploader/internal/files"
	"github.com/zalando/go-keyring"
)

const credentialService = "Asset-Reuploader"

type sealedCredentials struct {
	Version int    `json:"version"`
	Nonce   string `json:"nonce"`
	Data    string `json:"data"`
}

func credentialKey(path string) (string, error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(absolute))), nil
}

func credentialCipher(path string, create bool) (cipher.AEAD, error) {
	id, err := credentialKey(path)
	if err != nil {
		return nil, err
	}
	encoded, err := keyring.Get(credentialService, id)
	if errors.Is(err, keyring.ErrNotFound) && create {
		key := make([]byte, 32)
		if _, err = rand.Read(key); err != nil {
			return nil, err
		}
		encoded = base64.StdEncoding.EncodeToString(key)
		err = keyring.Set(credentialService, id, encoded)
	}
	if err != nil {
		return nil, fmt.Errorf("OS credential store unavailable or key missing: %w", err)
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, errors.New("invalid credential store key")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func saveSealed(path string, creds accountCredentials) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	aead, err := credentialCipher(path, true)
	if err != nil {
		return err
	}
	plain, err := json.Marshal(creds)
	if err != nil {
		return err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return err
	}
	sealed := sealedCredentials{Version: 1, Nonce: base64.StdEncoding.EncodeToString(nonce),
		Data: base64.StdEncoding.EncodeToString(aead.Seal(nil, nonce, plain, nil))}
	data, err := json.Marshal(sealed)
	if err != nil {
		return err
	}
	return files.WritePrivate(path, data)
}

func loadSealed(path string) (accountCredentials, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return accountCredentials{}, err
	}
	var sealed sealedCredentials
	if err = json.Unmarshal(data, &sealed); err != nil {
		return accountCredentials{}, err
	}
	if sealed.Version == 0 {
		var legacy accountCredentials
		if err = json.Unmarshal(data, &legacy); err != nil || legacy.UserID <= 0 || legacy.Cookie == "" || legacy.APIKey == "" {
			return accountCredentials{}, errors.New("invalid legacy profile")
		}
		if err = saveSealed(path, legacy); err != nil {
			return accountCredentials{}, err
		}
		return legacy, nil
	}
	if sealed.Version != 1 {
		return accountCredentials{}, errors.New("unsupported credential format")
	}
	aead, err := credentialCipher(path, false)
	if err != nil {
		return accountCredentials{}, err
	}
	nonce, err := base64.StdEncoding.DecodeString(sealed.Nonce)
	if err != nil || len(nonce) != aead.NonceSize() {
		return accountCredentials{}, errors.New("invalid credential nonce")
	}
	ciphertext, err := base64.StdEncoding.DecodeString(sealed.Data)
	if err != nil {
		return accountCredentials{}, err
	}
	plain, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return accountCredentials{}, errors.New("cannot decrypt profile")
	}
	var creds accountCredentials
	if err = json.Unmarshal(plain, &creds); err != nil || creds.UserID <= 0 || creds.Cookie == "" || creds.APIKey == "" {
		return accountCredentials{}, errors.New("invalid credentials")
	}
	return creds, nil
}
