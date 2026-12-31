package config

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestConfigEnvOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "prod")
	t.Setenv("GIN_MODE", "")
	t.Setenv("API_HOST", "0.0.0.0")
	t.Setenv("SERVER_PORT", "9090")
	t.Setenv("TOKEN_SECRET_KEY", "fastapi-compat-secret")
	t.Setenv("JWT_EXPIRE_MINUTES", "120")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Env != "prod" {
		t.Fatalf("expected env=prod, got %s", cfg.Env)
	}
	if cfg.Server.Mode != gin.ReleaseMode {
		t.Fatalf("expected release mode for prod, got %s", cfg.Server.Mode)
	}
	if cfg.Server.Port != 9090 {
		t.Fatalf("expected port 9090, got %d", cfg.Server.Port)
	}
	if cfg.JWT.SecretKey != "fastapi-compat-secret" {
		t.Fatalf("expected TOKEN_SECRET_KEY fallback, got %s", cfg.JWT.SecretKey)
	}
	if cfg.JWT.ExpireMinutes != 120 {
		t.Fatalf("expected expire 120, got %d", cfg.JWT.ExpireMinutes)
	}
}
