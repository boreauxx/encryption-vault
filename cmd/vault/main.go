package main

import (
	"log"

	"github.com/boreauxx/encryption-vault.gi/cmd/commands"
	"github.com/boreauxx/encryption-vault.gi/internal/database"
	"github.com/spf13/cobra"
)

func main() {
	repo, err := database.NewRepository()
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = repo.Close() }()

	rootCmd := &cobra.Command{
		Use: "vaultier",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	rootCmd.AddCommand(commands.NewInitCommand(repo))
	rootCmd.AddCommand(commands.NewAddCommand(repo))
	rootCmd.AddCommand(commands.NewGetCommand(repo))

	_ = rootCmd.Execute()
}
