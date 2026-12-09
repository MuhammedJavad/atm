package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"time"
)

type (
	Config struct {
		Authentication Authentication
		Database       Database
		App            App
		Serve          Serve
	}
	Authentication struct {
		SigningKey       string
		SigningAlgorithm string
		AccessLifetime   time.Duration
	}
	Database struct {
		Driver          string
		URL             string
		MaxOpen         int
		MaxIdle         int
		ConnMaxLifetime time.Duration
	}
	App   struct{ Environment string }
	Serve struct {
		Host string
		Port int
	}
)

func (w Serve) Address() string { return fmt.Sprintf("%s:%d", w.Host, w.Port) }

// Load reads environment variables with defaults, following insight-hub's config pattern.
func Load() *Config {
	driver := getString("DB_DRIVER", "postgres")
	maxOpen, maxIdle, connMaxLifetime := 20, 5, time.Hour
	if driver == "sqlite" {
		// Serialize writes and keep in-memory databases on a single connection.
		maxOpen, maxIdle, connMaxLifetime = 1, 1, 0
	}
	return &Config{
		Authentication: Authentication{
			SigningKey:       os.Getenv("JWT_SIGNING_KEY"),
			SigningAlgorithm: getString("JWT_SIGNING_ALGORITHM", "HS256"),
			AccessLifetime:   24 * time.Hour,
		},
		Database: Database{
			Driver:          driver,
			URL:             getString("DATABASE_URL", ""),
			MaxOpen:         getInt("DB_MAX_OPEN_CONNS", maxOpen),
			MaxIdle:         getInt("DB_MAX_IDLE_CONNS", maxIdle),
			ConnMaxLifetime: connMaxLifetime,
		},
		App: App{Environment: getString("APP_ENVIRONMENT", "production")},
		Serve: Serve{
			Host: getString("APP_SERVER_HTTP_HOST", "127.0.0.1"),
			Port: getInt("PORT", getInt("APP_SERVER_HTTP_PORT", 5100)),
		},
	}
}

func getString(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

func getInt(key string, fallback int) int {
	if value, err := strconv.Atoi(getString(key, "")); err == nil {
		return value
	}
	return fallback
}

func (c *Config) Validate() error {
	if c.Authentication.SigningAlgorithm != "HS256" {
		return fmt.Errorf("JWT_SIGNING_ALGORITHM must be HS256")
	}
	if len(c.Authentication.SigningKey) < 32 {
		return fmt.Errorf("JWT_SIGNING_KEY must contain at least 32 bytes")
	}
	if c.Serve.Port < 1 || c.Serve.Port > 65535 {
		return fmt.Errorf("invalid HTTP port")
	}
	switch c.Database.Driver {
	case "sqlite":
		if c.Database.URL == "" {
			return fmt.Errorf("DATABASE_URL must be a SQLite filename or URI")
		}
	case "", "postgres", "postgresql":
		endpoint, err := url.Parse(c.Database.URL)
		if err != nil || (endpoint.Scheme != "postgres" && endpoint.Scheme != "postgresql") ||
			endpoint.Hostname() == "" ||
			endpoint.User == nil ||
			endpoint.Path == "" ||
			endpoint.Path == "/" {
			return fmt.Errorf("DATABASE_URL must be a PostgreSQL connection URL")
		}
	default:
		return fmt.Errorf("DB_DRIVER must be postgres or sqlite")
	}
	if c.Database.MaxOpen < 1 || c.Database.MaxIdle < 0 || c.Database.MaxIdle > c.Database.MaxOpen {
		return fmt.Errorf("invalid database pool configuration")
	}
	return nil
}
