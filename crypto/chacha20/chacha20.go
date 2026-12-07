package chacha20

import (
	"bytes"
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
)

const (
	formatVersion = 1
	saltSize      = 16
	headerSize    = 1 + saltSize + chacha20poly1305.NonceSizeX

	// The format version determines the Argon2id parameters.
	argonTime    = 2
	argonMemory  = 19 * 1024 // KiB
	argonThreads = 1
)

// Encrypt seals plaintext with XChaCha20-Poly1305 using an Argon2id key.
func Encrypt(plaintext, pass []byte) ([]byte, error) {
	header := make([]byte, headerSize, headerSize+len(plaintext)+chacha20poly1305.Overhead)
	header[0] = formatVersion
	if _, err := rand.Read(header[1:]); err != nil {
		return nil, err
	}
	salt, nonce := header[1:1+saltSize], header[1+saltSize:]
	aead, err := newAEAD(pass, salt)
	if err != nil {
		return nil, err
	}
	// Seal appends to header, and AEAD forbids dst overlapping the additional data.
	return aead.Seal(header, nonce, plaintext, bytes.Clone(header)), nil
}

// Decrypt derives the key from the stored salt and authenticates the message.
func Decrypt(encryptedMsg, pass []byte) ([]byte, error) {
	if len(encryptedMsg) < headerSize+chacha20poly1305.Overhead || encryptedMsg[0] != formatVersion {
		return nil, errors.New("invalid encrypted message")
	}
	header := encryptedMsg[:headerSize]
	salt, nonce := header[1:1+saltSize], header[1+saltSize:]
	aead, err := newAEAD(pass, salt)
	if err != nil {
		return nil, err
	}
	return aead.Open([]byte{}, nonce, encryptedMsg[headerSize:], header)
}

func newAEAD(pass, salt []byte) (cipher.AEAD, error) {
	key := argon2.IDKey(pass, salt, argonTime, argonMemory, argonThreads, chacha20poly1305.KeySize)
	defer clear(key)
	return chacha20poly1305.NewX(key)
}
