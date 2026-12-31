package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

const placeholderJWTSecret = "replace_with_random_secret"

// Config 应用全局配置
type Config struct {
	Env      string         `mapstructure:"-"`
	Server   ServerConfig   `mapstructure:"server"`
	Database DatabaseConfig `mapstructure:"database"`
	Redis    RedisConfig    `mapstructure:"redis"`
	JWT      JWTConfig      `mapstructure:"jwt"`
}

type ServerConfig struct {
	Host string `mapstructure:"host"`
	Port int    `mapstructure:"port"`
	Mode string `mapstructure:"mode"`
}

func (s ServerConfig) Addr() string {
	return fmt.Sprintf("%s:%d", s.Host, s.Port)
}

type DatabaseConfig struct {
	Host         string `mapstructure:"host"`
	Port         int    `mapstructure:"port"`
	Username     string `mapstructure:"username"`
	Password     string `mapstructure:"password"`
	Database     string `mapstructure:"database"`
	PoolSize     int    `mapstructure:"pool_size"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	Echo         bool   `mapstructure:"echo"`
}

// DSN 生成 GORM MySQL 连接串（固定 UTC 时区与 utf8mb4，与 FastAPI 对齐）
func (d DatabaseConfig) DSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC&allowNativePasswords=true",
		d.Username,
		d.Password,
		d.Host,
		d.Port,
		d.Database,
	)
}

type RedisConfig struct {
	Host     string `mapstructure:"host"`
	Port     int    `mapstructure:"port"`
	DB       int    `mapstructure:"db"`
	Password string `mapstructure:"password"`
}

func (r RedisConfig) Addr() string {
	return fmt.Sprintf("%s:%d", r.Host, r.Port)
}

type JWTConfig struct {
	SecretKey     string `mapstructure:"secret_key"`
	Algorithm     string `mapstructure:"algorithm"`
	ExpireMinutes int    `mapstructure:"expire_minutes"`
}

// Load 按单环境单文件加载配置：
// - 若设置 CONFIG_FILE，直接加载指定路径的 YAML 文件；
// - 否则按 APP_ENV（支持 dev / test / prod，默认 dev，兼容小写 env）加载 configs/config.<APP_ENV>.yaml。
func Load() (*Config, error) {
	appEnv := strings.TrimSpace(os.Getenv("APP_ENV"))
	if appEnv == "" {
		appEnv = strings.TrimSpace(os.Getenv("env"))
	}
	if appEnv == "" {
		appEnv = "dev"
	}
	appEnv = strings.ToLower(appEnv)
	if appEnv != "dev" && appEnv != "test" && appEnv != "prod" {
		return nil, fmt.Errorf("APP_ENV must be one of: dev, test, prod (got %q)", appEnv)
	}

	cfgPath := strings.TrimSpace(os.Getenv("CONFIG_FILE"))
	if cfgPath == "" {
		baseDir := findProjectRoot()
		cfgPath = filepath.Join(baseDir, "configs", fmt.Sprintf("config.%s.yaml", appEnv))
	}

	v := viper.New()
	v.SetConfigType("yaml")
	v.SetConfigFile(cfgPath)
	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, fmt.Errorf(
				"config file not found: %s (hint: copy configs/config.example.yaml to configs/config.%s.yaml)",
				cfgPath,
				appEnv,
			)
		}
		return nil, fmt.Errorf("read %s: %w", cfgPath, err)
	}

	cfg := &Config{
		Env: appEnv,
		Server: ServerConfig{
			Host: "127.0.0.1",
			Port: 8000,
			Mode: defaultGinMode(appEnv),
		},
		Database: DatabaseConfig{
			Host:         "localhost",
			Port:         3306,
			Username:     "root",
			Database:     "rengar_admin",
			PoolSize:     10,
			MaxIdleConns: 5,
		},
		Redis: RedisConfig{
			Host: "localhost",
			Port: 6379,
			DB:   1,
		},
		JWT: JWTConfig{
			Algorithm:     "HS256",
			ExpireMinutes: 60,
		},
	}

	if err := v.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config: %w", err)
	}
	if strings.TrimSpace(cfg.Server.Mode) == "" {
		cfg.Server.Mode = defaultGinMode(appEnv)
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

func defaultGinMode(appEnv string) string {
	switch appEnv {
	case "prod":
		return gin.ReleaseMode
	case "test":
		return gin.TestMode
	default:
		return gin.DebugMode
	}
}

func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	switch c.Server.Mode {
	case gin.DebugMode, gin.TestMode, gin.ReleaseMode:
	default:
		return fmt.Errorf("invalid server.mode: %q (must be debug, test, or release)", c.Server.Mode)
	}
	if c.Database.Host == "" || c.Database.Username == "" || c.Database.Database == "" {
		return errors.New("database host, username, and database must be configured")
	}
	if c.Database.PoolSize < 1 {
		c.Database.PoolSize = 5
	}
	if c.Database.MaxIdleConns < 1 || c.Database.MaxIdleConns > c.Database.PoolSize {
		c.Database.MaxIdleConns = min(5, c.Database.PoolSize)
	}
	if c.Redis.Host == "" || c.Redis.Port < 1 {
		return errors.New("redis host and port must be configured")
	}
	if strings.TrimSpace(c.JWT.SecretKey) == "" || (c.Env == "prod" && c.JWT.SecretKey == placeholderJWTSecret) {
		return errors.New("jwt.secret_key must be configured")
	}
	c.JWT.Algorithm = strings.ToUpper(strings.TrimSpace(c.JWT.Algorithm))
	switch c.JWT.Algorithm {
	case "HS256", "HS384", "HS512":
	default:
		return fmt.Errorf("unsupported jwt algorithm: %q (supported: HS256, HS384, HS512)", c.JWT.Algorithm)
	}
	if c.JWT.ExpireMinutes < 1 {
		return fmt.Errorf("invalid jwt expire_minutes: %d", c.JWT.ExpireMinutes)
	}
	return nil
}

// FindProjectRoot 返回项目根目录（供配置与 sql 脚本查找使用）
func FindProjectRoot() string {
	return findProjectRoot()
}

func findProjectRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	dir := wd
	for {
		if fileExists(filepath.Join(dir, "go.mod")) {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return wd
		}
		dir = parent
	}
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && !info.IsDir()
}
