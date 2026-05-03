package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"io"
)

// Encryptor defines encryption/decryption operations
type Encryptor interface {
	Encrypt(plaintext []byte) (string, error)
	EncryptString(plaintext string) (string, error)
	Decrypt(encodedData string) ([]byte, error)
	DecryptString(encodedData string) (string, error)
}

// encryptor provides AES-GCM encryption/decryption (unexported)
type encryptor struct {
	aead cipher.AEAD
}

// NewSecureProvider initializes AES-GCM cipher with the given key
// Key must be 16, 24, or 32 bytes (AES-128, AES-192, or AES-256)
func NewSecureProvider(key []byte) (Encryptor, error) {
	keyLen := len(key)
	if keyLen != 16 && keyLen != 24 && keyLen != 32 {
		return nil, errors.New("invalid key size: must be 16, 24, or 32 bytes")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	return &encryptor{aead: aesgcm}, nil
}

// Encrypt encrypts plaintext using AES-GCM
// Returns base64-encoded string of (nonce + ciphertext)
func (e *encryptor) Encrypt(plaintext []byte) (string, error) {
	// Generate random nonce
	nonce := make([]byte, e.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}

	// Seal the data (prepend nonce to ciphertext)
	ciphertext := e.aead.Seal(nonce, nonce, plaintext, nil)

	return base64.StdEncoding.EncodeToString(ciphertext), nil
}

// EncryptString encrypts a string and returns base64-encoded ciphertext
func (e *encryptor) EncryptString(plaintext string) (string, error) {
	return e.Encrypt([]byte(plaintext))
}

// Decrypt decrypts base64-encoded ciphertext using AES-GCM
// Returns original plaintext bytes
func (e *encryptor) Decrypt(encodedData string) ([]byte, error) {
	data, err := base64.StdEncoding.DecodeString(encodedData)
	if err != nil {
		return nil, err
	}

	nonceSize := e.aead.NonceSize()
	if len(data) < nonceSize {
		return nil, errors.New("ciphertext too short")
	}

	// Split nonce and ciphertext
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]

	return e.aead.Open(nil, nonce, ciphertext, nil)
}

// DecryptString decrypts base64-encoded ciphertext and returns string
func (e *encryptor) DecryptString(encodedData string) (string, error) {
	plaintext, err := e.Decrypt(encodedData)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}
