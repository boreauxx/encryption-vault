package commands

import (
	"bytes"
	"errors"
	"fmt"

	"github.com/boreauxx/encryption-vault.gi/internal/database"
	"github.com/boreauxx/encryption-vault.gi/internal/vault"
	"github.com/spf13/cobra"
)

func NewInitCommand(repo *database.Repository) *cobra.Command {
	return &cobra.Command{
		Use:          "init",
		Short:        "Initialize the vault by providing a secure password.",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			pwd, err := getPassword()
			if err != nil {
				return err
			}

			settings, err := vault.NewSettings(pwd)
			if err != nil {
				return err
			}

			return repo.SetSettings(settings)
		},
	}
}

func getPassword() ([]byte, error) {
	pw1, err := vault.PromptPassword("provide a password (minimum 12 characters): ")
	if err != nil {
		return nil, err
	}

	pw2, err := vault.PromptPassword("confirm master password: ")
	if err != nil {
		return nil, err
	}

	if !bytes.Equal(pw1, pw2) {
		return nil, errors.New("passwords do not match")
	}
	if len(pw1) < 12 {
		return nil, fmt.Errorf("password is too short: required: 12 characters, got: %d", len(pw1))
	}

	return pw1, nil
}
