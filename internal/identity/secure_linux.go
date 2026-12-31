package identity

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"os"

	"path/filepath"
	"sync"
)

// Only the random key identifier lives on disk. Never replace a missing
// key when Secret Service is locked or unavailable.
var keyMu sync.Mutex

func sessionCipher(create bool) (cipher.AEAD, error) {
	keyMu.Lock()
	defer keyMu.Unlock()
	home, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	dir := filepath.Join(home, "sintet")
	file := filepath.Join(dir, "key-id")
	id, err := os.ReadFile(file)
	fresh := create && errors.Is(err, os.ErrNotExist)
	if err != nil && !fresh {
		return nil, err
	}
	unavailable := errKeyringLocked
	var key []byte
	if fresh {
		if err = os.MkdirAll(dir, 0700); err != nil {
			return nil, err
		}
		nonce := make([]byte, 16)
		rand.Read(nonce)
		id = []byte(hex.EncodeToString(nonce))
		key = make([]byte, 32)
		rand.Read(key)
		if _, err = systemKey(string(id), hex.EncodeToString(key)); err != nil {
			return nil, err
		}
		f, e := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if e != nil {
			return nil, e
		}
		_, e = f.Write(id)
		closeErr := f.Close()
		if e != nil {
			return nil, e
		}
		if closeErr != nil {
			return nil, closeErr
		}
	} else {
		if _, err = hex.DecodeString(string(id)); err != nil || len(id) != 32 {
			return nil, unavailable
		}
		raw, e := systemKey(string(id), "")
		if e != nil {
			return nil, e
		}
		key, err = hex.DecodeString(raw)
		if err != nil || len(key) != 32 {
			return nil, unavailable
		}
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}
func protect(data []byte) ([]byte, error) {
	a, err := sessionCipher(true)
	if err != nil {
		return nil, err
	}
	return a.Seal(nil, nil, data, nil), nil
}
func unprotect(data []byte) ([]byte, error) {
	a, err := sessionCipher(false)
	if err != nil {
		return nil, err
	}
	return a.Open(nil, nil, data, nil)
}
