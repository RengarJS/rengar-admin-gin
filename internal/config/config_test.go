package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestLoadSingleFilePerEnv(t *testing.T) {
	tmpDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tmpDir, "go.mod"), []byte("module tmp\n"), 0o600); err != nil {
		t.Fatalf("write go.mod: %v", err)
	}
	configsDir := filepath.Join(tmpDir, "configs")
	if err := os.MkdirAll(configsDir, 0o755); err != nil {
		t.Fatalf("mkdir configs: %v", err)
	}
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(configsDir, name), []byte(body), 0o600); err != nil {
			t.Fatalf("write %s: %v", name, err)
		}
	}

	t.Chdir(tmpDir)
	t.Setenv("CONFIG_FILE", "")

	// 1. 缺失配置文件时直接报错
	t.Setenv("APP_ENV", "prod")
	if _, err := Load(); err == nil {
		t.Fatalf("expected error when configs/config.prod.yaml is missing")
	}

	// 2. 生产环境使用占位密钥时拒绝启动
	write("config.prod.yaml", `
server:
  host: "0.0.0.0"
  port: 8000
  mode: "release"
database:
  host: "mysql8"
  port: 3306
  username: "rengar_admin"
  password: "prod_db_password"
  database: "rengar_admin"
redis:
  host: "redis"
  port: 6379
  db: 1
  password: "prod_redis_password"
jwt:
  secret_key: "replace_with_random_secret"
  algorithm: "HS256"
  expire_minutes: 60
`)
	if _, err := Load(); err == nil {
		t.Fatalf("expected error for placeholder prod jwt.secret_key")
	}

	// 3. 生产配置合法且不受无关进程环境变量干扰
	write("config.prod.yaml", `
server:
  host: "0.0.0.0"
  port: 8080
  mode: "release"
database:
  host: "mysql8"
  port: 3306
  username: "rengar_admin"
  password: "prod_db_password"
  database: "rengar_admin"
redis:
  host: "redis"
  port: 6379
  db: 1
  password: "prod_redis_password"
jwt:
  secret_key: "prod_jwt_secret"
  algorithm: "HS256"
  expire_minutes: 120
`)
	t.Setenv("SERVER_PORT", "9999")
	t.Setenv("JWT_SECRET", "ignored-env-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load prod failed: %v", err)
	}
	if cfg.Env != "prod" || cfg.Server.Mode != gin.ReleaseMode || cfg.Server.Port != 8080 {
		t.Fatalf("unexpected prod server config: env=%s server=%+v", cfg.Env, cfg.Server)
	}
	if cfg.Database.Host != "mysql8" || cfg.Database.Password != "prod_db_password" {
		t.Fatalf("unexpected prod database config: %+v", cfg.Database)
	}
	if cfg.JWT.SecretKey != "prod_jwt_secret" || cfg.JWT.ExpireMinutes != 120 {
		t.Fatalf("unexpected prod jwt config: %+v", cfg.JWT)
	}

	// 4. 默认 dev 环境加载 configs/config.dev.yaml
	write("config.dev.yaml", `
server:
  host: "127.0.0.1"
  port: 8000
database:
  host: "localhost"
  port: 3306
  username: "root"
  password: "dev_db_password"
  database: "rengar_admin"
redis:
  host: "localhost"
  port: 6379
  db: 1
jwt:
  secret_key: "dev_jwt_secret"
`)
	t.Setenv("APP_ENV", "")
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load dev failed: %v", err)
	}
	if cfg.Env != "dev" || cfg.Server.Mode != gin.DebugMode || cfg.JWT.SecretKey != "dev_jwt_secret" {
		t.Fatalf("unexpected dev config: %+v", cfg)
	}

	// 5. 支持 CONFIG_FILE 直接指定配置文件路径
	customPath := filepath.Join(tmpDir, "custom.yaml")
	if err := os.WriteFile(customPath, []byte(`
server:
  port: 8123
database:
  host: "127.0.0.1"
  port: 3306
  username: "root"
  database: "rengar_admin"
redis:
  host: "127.0.0.1"
  port: 6379
  db: 2
jwt:
  secret_key: "custom_secret"
`), 0o600); err != nil {
		t.Fatalf("write custom.yaml: %v", err)
	}
	t.Setenv("CONFIG_FILE", customPath)
	cfg, err = Load()
	if err != nil {
		t.Fatalf("Load via CONFIG_FILE failed: %v", err)
	}
	if cfg.Server.Port != 8123 || cfg.Redis.DB != 2 || cfg.JWT.SecretKey != "custom_secret" {
		t.Fatalf("unexpected custom config: %+v", cfg)
	}
}
