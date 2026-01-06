package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Encrypt encrypts plaintext using the given key (AES-256-GCM).
func Encrypt(plaintext []byte, key []byte) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// Decrypt decrypts base64 encoded ciphertext using the given key.
func Decrypt(cryptoText string, key []byte) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(cryptoText)
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(ciphertext) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := ciphertext[:nonceSize], ciphertext[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// DeriveKey generates a 32-byte key from a master key and a user-specific secret.
// For simplicity, we just hash them together or use a simple XOR if they are already keys.
// In a real app, use HKDF.
func DeriveKey(masterKey, userSecret []byte) []byte {
	// Simple implementation for now: XOR or basic combination
	// A better way would be HKDF-SHA256
	key := make([]byte, 32)
	for i := 0; i < 32; i++ {
		m := byte(0)
		if i < len(masterKey) {
			m = masterKey[i]
		}
		u := byte(0)
		if i < len(userSecret) {
			u = userSecret[i]
		}
		key[i] = m ^ u
	}
	return key
}

// GenerateRandomKey generates a random 32-byte key.
func GenerateRandomKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}
