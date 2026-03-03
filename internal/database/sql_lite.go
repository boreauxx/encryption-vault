package database

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/boreauxx/encryption-vault.gi/internal/vault"
	_ "modernc.org/sqlite"
)

type Repository struct {
	db *sql.DB
}

func NewRepository() (*Repository, error) {
	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("cannot resolve executable path: %w", err)
	}

	execDir := filepath.Dir(exePath)
	databasePath := filepath.Join(execDir, "vaultier.db")

	db, err := sql.Open("sqlite", databasePath)
	if err != nil {
		return nil, fmt.Errorf("sqlite: open database: %w", err)
	}

	if err = db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite: ping database: %w", err)
	}

	if _, err = db.Exec(migrations); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("sqlite: create settings table: %w", err)
	}

	return &Repository{db: db}, nil
}

func (repo *Repository) Close() error {
	return repo.db.Close()
}

func (repo *Repository) GetSettings() (*vault.Settings, error) {
	settings := new(vault.Settings)

	err := repo.db.QueryRow(getSettings).Scan(
		&settings.Salt,
		&settings.Nonce,
		&settings.Ciphertext,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("settings not found, run vaultier init")
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite: get settings: %w", err)
	}

	return settings, nil
}

func (repo *Repository) SetSettings(settings *vault.Settings) error {
	_, err := repo.db.Exec(
		setSettings,
		settings.Salt,
		settings.Nonce,
		settings.Ciphertext,
	)
	if err != nil {
		return fmt.Errorf("sqlite: set settings: %w", err)
	}
	return nil
}

func (repo *Repository) GetSecret(name string) (*Secret, error) {
	secret := new(Secret)

	err := repo.db.QueryRow(getSecret, name).Scan(
		&secret.ID,
		&secret.Name,
		&secret.Secrets,
		&secret.Notes,
		&secret.CreatedAt,
		&secret.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, errors.New("secret not found")
	}
	if err != nil {
		return nil, fmt.Errorf("sqlite: get secret: %w", err)
	}
	return secret, nil
}

func (repo *Repository) SetSecret(secret *Secret) error {
	_, err := repo.db.Exec(
		setSecret,
		secret.Name,
		secret.Secrets,
		secret.Notes,
	)
	if err != nil {
		return fmt.Errorf("sqlite: set secret: %w", err)
	}
	return nil
}
