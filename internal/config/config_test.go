package config

import (
	"os"
	"path/filepath"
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

func TestConfigLoadsEnvLocalYAML(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module tmp\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	configsDir := filepath.Join(tmpDir, "configs")
	if err := os.MkdirAll(configsDir, 0o755); err != nil {
		t.Fatalf("mkdir configs: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configsDir, "config.yaml"), []byte(`
server:
  host: "0.0.0.0"
  port: 8000
database:
  host: "localhost"
  port: 3306
  username: "root"
  database: "rengar_admin"
redis:
  host: "localhost"
  port: 6379
  db: 1
jwt:
  secret_key: "default_secret"
  algorithm: "HS256"
  expire_minutes: 60
`), 0o600); err != nil {
		t.Fatalf("write config.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configsDir, "config.prod.yaml"), []byte(`
server:
  mode: "release"
database:
  host: "mysql8"
`), 0o600); err != nil {
		t.Fatalf("write config.prod.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(configsDir, "config.prod.local.yaml"), []byte(`
database:
  password: "prod_db_password"
redis:
  password: "prod_redis_password"
jwt:
  secret_key: "prod_jwt_secret"
`), 0o600); err != nil {
		t.Fatalf("write config.prod.local.yaml: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	t.Cleanup(func() { _ = os.Chdir(origWD) })
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("chdir: %v", err)
	}

	unsetEnvForTest := func(key string) {
		if old, existed := os.LookupEnv(key); existed {
			t.Cleanup(func() { _ = os.Setenv(key, old) })
			_ = os.Unsetenv(key)
		}
	}

	t.Setenv("APP_ENV", "prod")
	unsetEnvForTest("GIN_MODE")
	unsetEnvForTest("DB_PASSWORD")
	unsetEnvForTest("REDIS_PASSWORD")
	unsetEnvForTest("JWT_SECRET")
	unsetEnvForTest("TOKEN_SECRET_KEY")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.Database.Host != "mysql8" {
		t.Fatalf("expected database.host=mysql8, got %q", cfg.Database.Host)
	}
	if cfg.Database.Password != "prod_db_password" {
		t.Fatalf("expected database.password from config.prod.local.yaml, got %q", cfg.Database.Password)
	}
	if cfg.Redis.Password != "prod_redis_password" {
		t.Fatalf("expected redis.password from config.prod.local.yaml, got %q", cfg.Redis.Password)
	}
	if cfg.JWT.SecretKey != "prod_jwt_secret" {
		t.Fatalf("expected jwt.secret_key from config.prod.local.yaml, got %q", cfg.JWT.SecretKey)
	}
}
