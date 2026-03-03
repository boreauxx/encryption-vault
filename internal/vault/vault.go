package vault

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"syscall"

	"golang.org/x/crypto/argon2"
	"golang.org/x/crypto/chacha20poly1305"
	"golang.org/x/crypto/ssh/terminal"
)

const (
	ArgonTime    = 3
	ArgonMemory  = 64 * 1024
	ArgonThreads = 4
	KeyLength    = 32
	Secret       = "vaultier-sentinel:v1"
)

type Settings struct {
	Salt       []byte
	Nonce      []byte
	Ciphertext []byte
}

func NewSettings(pwd []byte) (*Settings, error) {
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return nil, fmt.Errorf("could not generate salt: %v", err)
	}

	key := argon2.IDKey(
		pwd,
		salt,
		ArgonTime,
		ArgonMemory,
		ArgonThreads,
		KeyLength,
	)

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, fmt.Errorf("could not generate aead key: %v", err)
	}

	nonce := make([]byte, aead.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return nil, fmt.Errorf("could not generate nonce: %v", err)
	}

	ciphertext := aead.Seal(nil, nonce, []byte(Secret), nil)

	settings := &Settings{
		Salt:       salt,
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}

	return settings, nil
}

func Unlock(settings *Settings) ([]byte, error) {
	pwd, err := PromptPassword("enter password (leave empty to skip): ")
	if err != nil {
		return nil, err
	}

	if len(pwd) == 0 {
		return nil, nil
	}

	key := argon2.IDKey(
		pwd,
		settings.Salt,
		ArgonTime,
		ArgonMemory,
		ArgonThreads,
		KeyLength,
	)

	aead, err := chacha20poly1305.NewX(key)
	if err != nil {
		return nil, err
	}

	pt, err := aead.Open(nil, settings.Nonce, settings.Ciphertext, nil)
	if err != nil || !bytes.Equal(pt, []byte(Secret)) {
		return nil, errors.New("the password you've entered is incorrect")
	}

	return key, nil
}

func PromptPassword(prompt string) ([]byte, error) {
	fmt.Print(prompt)
	pw, err := terminal.ReadPassword(int(syscall.Stdin))
	fmt.Println()
	if err != nil {
		return nil, fmt.Errorf("error reading password: %w", err)
	}
	return pw, nil
}
