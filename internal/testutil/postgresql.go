package testutil

import (
	"net/url"
	"os"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// PostgreSQL gives each integration test an isolated schema in a test database.
func PostgreSQL(t *testing.T) (*gorm.DB, string) {
	t.Helper()
	dsn := os.Getenv("ATM_TEST_POSTGRES")
	if dsn == "" {
		t.Skip("set ATM_TEST_POSTGRES to run PostgreSQL integration tests")
	}
	options := &gorm.Config{TranslateError: true, Logger: logger.Default.LogMode(logger.Silent)}
	admin, err := gorm.Open(postgres.Open(dsn), options)
	require.NoError(t, err)
	adminPool, err := admin.DB()
	require.NoError(t, err)
	schema := "atm_test_" + uuid.New().String()[:8]
	require.NoError(t, admin.Exec("CREATE SCHEMA "+schema).Error)
	t.Cleanup(func() {
		require.NoError(t, admin.Exec("DROP SCHEMA "+schema+" CASCADE").Error)
		_ = adminPool.Close()
	})
	endpoint, err := url.Parse(dsn)
	require.NoError(t, err)
	query := endpoint.Query()
	query.Set("search_path", schema)
	endpoint.RawQuery = query.Encode()
	db, err := gorm.Open(postgres.New(postgres.Config{DSN: endpoint.String(), PreferSimpleProtocol: true}), options)
	require.NoError(t, err)
	pool, err := db.DB()
	require.NoError(t, err)
	pool.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = pool.Close() })
	return db, endpoint.String()
}
