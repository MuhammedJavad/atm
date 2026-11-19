package postgresql

import (
	"context"
	"errors"
	"fmt"
	"time"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/MuhammedJavad/atm/config"
	"github.com/MuhammedJavad/atm/pkg/outbox"
)

func New(ctx context.Context, config *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(
		postgres.New(postgres.Config{
			DSN:                  config.Database.URL,
			PreferSimpleProtocol: true,
		}),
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
	pool.SetConnMaxLifetime(time.Hour)
	if err := pool.PingContext(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ping database: %w", err), pool.Close())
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

func NewOutbox(db *gorm.DB) outbox.Outbox {
	return newOutbox(db)
}
