package command

import (
	"fmt"
	"log/slog"
	"os"

	"enthview-backend/pkg/bootstrap"
	"enthview-backend/pkg/database"
	"enthview-backend/pkg/database/migration"

	"github.com/spf13/cobra"
)

func NewDatabaseMigrateCommand() *cobra.Command {
	migrate := NewDatabaseMigrator()
	migrateCommand := &cobra.Command{
		Use:   "database:migrate",
		Short: "Run database migrations",
		RunE: func(_ *cobra.Command, _ []string) error {
			return migrate.Run()
		},
	}

	migrateCommand.Flags().StringVar(&migration.MigrationsPath, "path", "./db/migrations", "migrations path pattern")

	return migrateCommand
}

type DatabaseMigrator struct {
}

func NewDatabaseMigrator() *DatabaseMigrator {
	return &DatabaseMigrator{}
}

func (c *DatabaseMigrator) Run() error {
	return bootstrap.Container.Invoke(c.run)
}

func (c *DatabaseMigrator) run(dbFactory database.FactoryInterface) error {
	db, err := dbFactory.Create()
	if err != nil {
		return err
	}

	slog.Info("Migrating database")

	err = migration.Run(db)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	slog.Info("Database migration completed")
	return nil
}
