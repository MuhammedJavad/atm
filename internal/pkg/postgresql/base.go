package postgresql

import (
	"context"
	"fmt"
	"time"

	"go.uber.org/fx"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/MuhammedJavad/atm/config"
)

func New(lifecycle fx.Lifecycle, config *config.Config) (*gorm.DB, error) {
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: config.Database.URL, PreferSimpleProtocol: true}), &gorm.Config{TranslateError: true, DisableAutomaticPing: true, Logger: logger.Default.LogMode(logger.Silent)})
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
	lifecycle.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			if err := pool.PingContext(ctx); err != nil {
				return fmt.Errorf("ping database: %w", err)
			}
			return nil
		},
		OnStop: func(context.Context) error { return pool.Close() },
	})
	return db, nil
}
