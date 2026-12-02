package database

import (
	"fmt"
	"time"

	"github.com/cockroachdb/errors"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

type FactoryInterface interface {
	Create() (*gorm.DB, error)
}

type factory struct {
	mysqlConfig *mysql.Config
	config      *MySQLConfig
}

func newFactory(mysqlConfig *mysql.Config, settings *MySQLConfig) *factory {
	return &factory{mysqlConfig, settings}
}

func (f *factory) Create() (*gorm.DB, error) {
	logger := NewGormLogger()
	logger.LogMode(gormlogger.Warn)

	db, err := gorm.Open(
		mysql.New(*f.mysqlConfig),
		&gorm.Config{
			Logger: logger,
		},
	)

	if err != nil {
		return nil, errors.WithStack(err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, errors.WithStack(err)
	}

	sqlDB.SetConnMaxLifetime(time.Duration(f.config.ConnectionMaxLifeTime) * time.Minute)
	sqlDB.SetMaxIdleConns(f.config.MaxIdleConnections)
	sqlDB.SetMaxOpenConns(f.config.MaxOpenConnections)

	return db, nil
}

func BuildDSN(user, password, host string, port int, database string) string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?parseTime=true&collation=utf8mb4_general_ci&charset=utf8mb4&loc=Local&multiStatements=True",
		user,
		password,
		host,
		port,
		database,
	)
}
