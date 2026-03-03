package commands

import (
	"log"

	"github.com/boreauxx/encryption-vault.gi/internal/database"
	"github.com/spf13/cobra"
)

func NewGetCommand(repo *database.Repository) *cobra.Command {
	return &cobra.Command{
		Use:          "get",
		Short:        "Get secret by name.",
		Args:         cobra.ExactArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			name := args[0]

			secret, err := repo.GetSecret(name)
			if err != nil {
				return err
			}

			log.Println(secret)

			return nil
		},
	}
}
