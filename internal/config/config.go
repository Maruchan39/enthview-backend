package config

import (
	"github.com/Maruchan39/enthview-backend/pkg/database"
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
