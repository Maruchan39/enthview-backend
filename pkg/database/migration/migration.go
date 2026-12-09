package migration

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"enthview-backend/pkg/runtime"

	"github.com/cockroachdb/errors"
	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

var MigrationsPath string

func Run(db *gorm.DB) error {
	if MigrationsPath == "" {
		dir, err := runtime.GetDirectory()
		if err != nil {
			return err
		}

		MigrationsPath = fmt.Sprintf("%s/../../../db/migrations", dir)
	}

	migrations, err := getMigrations(fmt.Sprintf("%s/*.sql", MigrationsPath))
	if err != nil {
		return err
	}

	err = gormigrate.New(db, gormigrate.DefaultOptions, migrations).Migrate()
	if err != nil {
		return err
	}

	return nil
}

func getMigrations(pathPattern string) ([]*gormigrate.Migration, error) {
	filePaths, err := filepath.Glob(pathPattern)
	if err != nil {
		return nil, errors.WithStack(err)
	}

	sort.Strings(filePaths)
	migrations := make([]*gormigrate.Migration, len(filePaths))
	for i, path := range filePaths {
		migrations[i] = newFileMigration(path)
	}

	return migrations, nil
}

func newFileMigration(path string) *gormigrate.Migration {
	filename := filepath.Base(path)

	return &gormigrate.Migration{
		ID: filename,
		Migrate: func(tx *gorm.DB) error {
			content, err := os.ReadFile(path)
			if err != nil {
				return errors.WithStack(err)
			}

			tx.Exec(string(content))
			if tx.Error != nil {
				return errors.WithStack(tx.Error)
			}

			return nil
		},
	}
}
