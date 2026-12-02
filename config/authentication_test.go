package config

import (
    "testing"
    "time"
)

func TestLoadAccessLifetime(t *testing.T) {
    cfg := Load()
    if cfg.Authentication.AccessLifetime != 24*time.Hour {
        t.Fatalf("access lifetime = %s; want 24h", cfg.Authentication.AccessLifetime)
    }
}
