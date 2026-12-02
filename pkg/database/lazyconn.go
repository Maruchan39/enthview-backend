package database

import (
	"github.com/cockroachdb/errors"
	"gorm.io/gorm"
)

type LazyConnectionInterface interface {
	GetDB() (*gorm.DB, error)
	Close() error
}

type LazyConnection struct {
	factory FactoryInterface
	db      *gorm.DB
}

func NewLazyConnection(factory FactoryInterface) LazyConnectionInterface {
	return &LazyConnection{
		factory: factory,
		db:      nil,
	}
}

func (c *LazyConnection) GetDB() (*gorm.DB, error) {
	if c.db != nil {
		return c.db, nil
	}

	db, err := c.factory.Create()
	if err != nil {
		return nil, err
	}

	c.db = db

	return c.db, nil
}

func (c *LazyConnection) Close() error {
	if c.db == nil {
		return nil
	}

	sqlDB, err := c.db.DB()
	if err != nil {
		return errors.WithStack(err)
	}

	c.db = nil
	err = sqlDB.Close()
	if err != nil {
		return errors.WithStack(err)
	}

	return nil
}
