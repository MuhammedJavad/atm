package database

import (
	"context"
	"fmt"

	"github.com/MuhammedJavad/atm/migrations/sqlite"
	"gorm.io/gorm"
)

// initializeSQLite provisions only SQLite. PostgreSQL remains externally managed.
func initializeSQLite(ctx context.Context, db *gorm.DB) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(sqlite.Schema).Error; err != nil {
			return fmt.Errorf("initialize SQLite schema: %w", err)
		}
		return nil
	})
}
