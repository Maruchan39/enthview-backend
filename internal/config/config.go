package config

import (
	"enthview-backend/pkg/database"
	"os"

	"github.com/cockroachdb/errors"
	"github.com/ilyakaznacheev/cleanenv"
	"github.com/joho/godotenv"
)

type Config struct {
	Release  string `env:"ENV_RELEASE" env-default:"staging"`
	Logger   LoggerConfig
	Database DatabaseConfig
}

type LoggerConfig struct {
	Enable bool `env-default:"true"`
	Stdout StdoutLoggerConfig
}

type StdoutLoggerConfig struct {
	Level int `env-default:"0"`
}

type DatabaseConfig struct {
	MySQL database.MySQLConfig
}

func Load() (*Config, error) {
	cfg := &Config{}

	if _, err := os.Stat(".env"); err == nil {
		if err := godotenv.Load(".env"); err != nil {
			return nil, errors.WithStack(err)
		}
	}

	if err := cleanenv.ReadEnv(cfg); err != nil {
		return nil, errors.WithStack(err)
	}

	return cfg, nil
}
