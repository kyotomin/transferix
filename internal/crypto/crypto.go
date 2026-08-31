package crypto

import (
	"fmt"
	"transferix/internal/errors"

	"golang.org/x/crypto/chacha20poly1305"
)

func Encrypt(key []byte, nonce [24]byte, plaintext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create aead: %v", err)
	}

	ciphertext := aead.Seal(nil, nonce[:], plaintext, nil)
	return ciphertext, nil
}

func Decrypt(key []byte, nonce [24]byte, ciphertext []byte) ([]byte, error) {
	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create aead: %v", err)
	}

	plaintext, err := aead.Open(nil, nonce[:], ciphertext, nil)
	if err != nil {
		return nil, errors.ErrDecryptionFailed
	}

	return plaintext, nil
}
