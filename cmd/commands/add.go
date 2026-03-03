package commands

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boreauxx/encryption-vault.gi/internal/database"
	"github.com/boreauxx/encryption-vault.gi/internal/vault"
	"github.com/spf13/cobra"
)

func NewAddCommand(repo *database.Repository) *cobra.Command {
	var notes string
	var secrets []string

	cmd := &cobra.Command{
		Use:          "add <name>",
		Short:        "Add and store credentials securely.",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			kv := make(map[string]string)
			for _, s := range secrets {
				k, v, ok := strings.Cut(s, "=")
				if !ok || strings.TrimSpace(k) == "" {
					return fmt.Errorf("invalid --secret %q (expected key=value)", s)
				}
				k = strings.TrimSpace(k)
				v = strings.TrimSpace(v)
				if _, exists := kv[k]; exists {
					return fmt.Errorf("duplicate secret key %q", k)
				}
				kv[k] = v
			}

			bytes, err := json.Marshal(kv)
			if err != nil {
				return fmt.Errorf("could not serialize secrets: %w", err)
			}

			settings, err := repo.GetSettings()
			if err != nil {
				return err
			}

			key, err := vault.Unlock(settings)
			if err != nil {
				return err
			}
			if key == nil {
				return nil
			}

			secret := &database.Secret{
				Name:    name,
				Secrets: bytes,
				Notes:   notes,
			}

			return repo.SetSecret(secret)
		},
	}

	cmd.Flags().StringVar(&notes, "notes", "", "Notes about this entry")
	cmd.Flags().StringArrayVar(&secrets, "secret", nil,
		`Secret in key=value form. Repeat: --secret api_key=... --secret "other=with spaces"`,
	)

	return cmd
}
