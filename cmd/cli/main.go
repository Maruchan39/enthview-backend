package main

import (
	"fmt"
	"log"
	"os"

	"enthview-backend/internal/command"
	"enthview-backend/internal/provider"

	"github.com/cockroachdb/errors"
	"github.com/getsentry/sentry-go"
	"github.com/spf13/cobra"
)

func main() {
	rootCommand := &cobra.Command{
		Use: "cli",
		PersistentPreRun: func(_ *cobra.Command, _ []string) {
			app := provider.New()
			app.Provide()
		},
	}

	defer sentry.Recover()

	databaseMigrateCommand := command.NewDatabaseMigrateCommand()

	rootCommand.AddCommand(databaseMigrateCommand)
	rootCommand.CompletionOptions.DisableDefaultCmd = true

	if err := rootCommand.Execute(); err != nil {
		log.Fatal("Failed to execute command",
			"error", err,
			"stack", fmt.Sprintf("%+v", errors.WithStack(err)),
		)
	}

	os.Exit(0)
}
