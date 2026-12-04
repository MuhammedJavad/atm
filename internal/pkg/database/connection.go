package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/glebarez/sqlite"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/MuhammedJavad/atm/config"
)

func New(ctx context.Context, config *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(dialector(config),
		&gorm.Config{
			TranslateError:       true,
			DisableAutomaticPing: true,
			Logger:               logger.Default.LogMode(logger.Silent),
		},
	)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	pool, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("get database pool: %w", err)
	}
	pool.SetMaxOpenConns(config.Database.MaxOpen)
	pool.SetMaxIdleConns(config.Database.MaxIdle)
	pool.SetConnMaxLifetime(config.Database.ConnMaxLifetime)
	if err := pool.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ping database: %w", err), pool.Close())
	}

	if config.Database.Driver == "sqlite" {
		if err := initializeSQLite(ctx, db); err != nil {
			return nil, errors.Join(err, pool.Close())
		}
	}
	return db, nil
}

func Close(db *gorm.DB) error {
	pool, err := db.DB()
	if err != nil {
		return err
	}
	return pool.Close()
}

func dialector(config *config.Config) gorm.Dialector {
	if config.Database.Driver == "sqlite" {
		separator := "?"
		if strings.Contains(config.Database.URL, "?") {
			separator = "&"
		}
		return sqlite.Open(config.Database.URL + separator +
			"_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)")
	}

	return gorm.Dialector(postgres.New(postgres.Config{
		DSN:                  config.Database.URL,
		PreferSimpleProtocol: true,
	}))
}
