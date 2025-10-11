package unit

import (
	"auth/config"
	"os"
	"testing"
)

func TestLoadConfigDefaults(t *testing.T) {
	os.Setenv("DATABASE_URL", "postgres://user:pass@localhost:5432/db")
	os.Setenv("JWT_SECRET", "supersecret")
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.DatabaseURL == "" || cfg.JWTSecret == "" {
		t.Error("expected non-empty config values")
	}
}
