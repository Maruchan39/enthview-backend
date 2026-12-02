package database

import (
	"enthview-backend/pkg/bootstrap"

	"gorm.io/driver/mysql"
)

func Provide() {
	bootstrap.Provide(func(config *MySQLConfig) *mysql.Config {
		return &mysql.Config{
			DSN: BuildDSN(
				config.User,
				config.Password,
				config.Host,
				config.Port,
				config.Database,
			),
		}
	})

	bootstrap.Provide(newFactory)
	bootstrap.Provide(func(factory *factory) FactoryInterface {
		return factory
	})

	bootstrap.Provide(NewLazyConnection)
}
