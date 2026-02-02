package auth

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"

	"golang.org/x/crypto/pbkdf2"
)

// GenerateRandomHexStr returns crypto random hex string of length n
// It will return an error if the system's secure random
// number generator fails to function correctly, in which
// case the caller should not continue.
func GenerateRandomHexStr(n int) (string, error) {
	if n < 1 {
		return "", errors.New("n must be greater than 0")
	}
	// } else if n == 6 {
	// 	return "112233", nil // For testing purposes only
	// }
	l := (n + n%2) / 2
	b := make([]byte, l)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%X", b)[:n], nil
}

// Encrypt encrypts plaintext using the given key (AES-256-GCM).
// Returns the raw encrypted bytes (nonce + ciphertext + tag).
func Encrypt(plaintext []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}

	// Seal appends the ciphertext to the nonce
	ciphertext := gcm.Seal(nonce, nonce, plaintext, nil)
	return ciphertext, nil
}

// Decrypt decrypts raw ciphertext bytes using the given key.
func Decrypt(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	return gcm.Open(nil, nonce, ciphertext, nil)
}

// DeriveKey generates a 32-byte key from a master key and a user-specific secret using PBKDF2.
func DeriveKey(masterKey, userSecret []byte) []byte {
	// salt is userSecret, iterations 4096, keylen 32, sha256
	return pbkdf2.Key(masterKey, userSecret, 4096, 32, sha256.New)
}

// GenerateRandomKey generates a random 32-byte key.
func GenerateRandomKey() ([]byte, error) {
	key := make([]byte, 32)
	if _, err := io.ReadFull(rand.Reader, key); err != nil {
		return nil, err
	}
	return key, nil
}
