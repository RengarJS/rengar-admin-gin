package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
)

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

// Load 加载配置，优先级从低到高：
// 1. configs/config.yaml
// 2. configs/config.<APP_ENV>.yaml
// 3. configs/config.<APP_ENV>.local.yaml（各环境私有敏感配置，已被 Git 忽略）
// 4. configs/config.local.yaml（仅 dev 环境自动加载，已被 Git 忽略）
// 5. 进程环境变量（最高优先级，支持 Gin 风格与 FastAPI 兼容变量名）
func Load() (*Config, error) {
	baseDir := findProjectRoot()

	// 先解析环境标识，优先标准大写 APP_ENV，兼容 FastAPI 小写 env，默认 dev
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

	v := viper.New()
	v.SetConfigType("yaml")

	// 1. 基础配置
	baseCfgPath := filepath.Join(baseDir, "configs", "config.yaml")
	if fileExists(baseCfgPath) {
		v.SetConfigFile(baseCfgPath)
		if err := v.ReadInConfig(); err != nil {
			return nil, fmt.Errorf("read %s: %w", baseCfgPath, err)
		}
	}

	// 2. 按环境叠加配置
	envCfgPath := filepath.Join(baseDir, "configs", fmt.Sprintf("config.%s.yaml", appEnv))
	if fileExists(envCfgPath) {
		v.SetConfigFile(envCfgPath)
		if err := v.MergeInConfig(); err != nil {
			return nil, fmt.Errorf("merge %s: %w", envCfgPath, err)
		}
	}

	// 3. 按环境叠加私有敏感配置（Git 忽略，支持 dev / test / prod）
	envLocalCfgPath := filepath.Join(baseDir, "configs", fmt.Sprintf("config.%s.local.yaml", appEnv))
	if fileExists(envLocalCfgPath) {
		v.SetConfigFile(envLocalCfgPath)
		if err := v.MergeInConfig(); err != nil {
			return nil, fmt.Errorf("merge %s: %w", envLocalCfgPath, err)
		}
	}

	// 4. dev 环境自动叠加本地私有配置（Git 忽略）
	if appEnv == "dev" {
		localCfgPath := filepath.Join(baseDir, "configs", "config.local.yaml")
		if fileExists(localCfgPath) {
			v.SetConfigFile(localCfgPath)
			if err := v.MergeInConfig(); err != nil {
				return nil, fmt.Errorf("merge %s: %w", localCfgPath, err)
			}
		}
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

	// 4. 环境变量覆盖（最高优先级）
	applyEnvOverrides(cfg)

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

func applyEnvOverrides(cfg *Config) {
	if v := firstEnv("GIN_MODE"); v != "" {
		cfg.Server.Mode = v
	} else if cfg.Server.Mode == "" {
		cfg.Server.Mode = defaultGinMode(cfg.Env)
	}

	if v := firstEnv("SERVER_HOST", "API_HOST"); v != "" {
		cfg.Server.Host = v
	}
	if v, ok := firstEnvInt("SERVER_PORT", "API_PORT"); ok {
		cfg.Server.Port = v
	}

	if v := firstEnv("DB_HOST"); v != "" {
		cfg.Database.Host = v
	}
	if v, ok := firstEnvInt("DB_PORT"); ok {
		cfg.Database.Port = v
	}
	if v := firstEnv("DB_USERNAME"); v != "" {
		cfg.Database.Username = v
	}
	if v, ok := lookupFirstEnv("DB_PASSWORD"); ok {
		cfg.Database.Password = v
	}
	if v := firstEnv("DB_DATABASE"); v != "" {
		cfg.Database.Database = v
	}
	if v, ok := firstEnvInt("DB_POOL_SIZE"); ok {
		cfg.Database.PoolSize = v
	}
	if v, ok := firstEnvInt("DB_MAX_IDLE_CONNS"); ok {
		cfg.Database.MaxIdleConns = v
	}
	if v, ok := firstEnvBool("DB_ECHO"); ok {
		cfg.Database.Echo = v
	}

	if v := firstEnv("REDIS_HOST"); v != "" {
		cfg.Redis.Host = v
	}
	if v, ok := firstEnvInt("REDIS_PORT"); ok {
		cfg.Redis.Port = v
	}
	if v, ok := firstEnvInt("REDIS_DB"); ok {
		cfg.Redis.DB = v
	}
	if v, ok := lookupFirstEnv("REDIS_PASSWORD"); ok {
		cfg.Redis.Password = v
	}

	if v := firstEnv("JWT_SECRET", "TOKEN_SECRET_KEY"); v != "" {
		cfg.JWT.SecretKey = v
	}
	if v := firstEnv("JWT_ALGORITHM", "TOKEN_ALGORITHM"); v != "" {
		cfg.JWT.Algorithm = strings.ToUpper(v)
	}
	if v, ok := firstEnvInt("JWT_EXPIRE_MINUTES", "TOKEN_EXPIRE_MINUTES"); ok {
		cfg.JWT.ExpireMinutes = v
	}
}

func (c *Config) Validate() error {
	if c.Server.Port < 1 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}
	switch c.Server.Mode {
	case gin.DebugMode, gin.TestMode, gin.ReleaseMode:
	default:
		return fmt.Errorf("invalid GIN_MODE/server.mode: %q (must be debug, test, or release)", c.Server.Mode)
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
	if c.JWT.SecretKey == "" {
		return errors.New("jwt secret_key (JWT_SECRET / TOKEN_SECRET_KEY) must be configured")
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

func firstEnv(keys ...string) string {
	for _, k := range keys {
		if v := strings.TrimSpace(os.Getenv(k)); v != "" {
			return v
		}
	}
	return ""
}

func lookupFirstEnv(keys ...string) (string, bool) {
	for _, k := range keys {
		if v, ok := os.LookupEnv(k); ok {
			return v, true
		}
	}
	return "", false
}

func firstEnvInt(keys ...string) (int, bool) {
	for _, k := range keys {
		if raw := strings.TrimSpace(os.Getenv(k)); raw != "" {
			if n, err := strconv.Atoi(raw); err == nil {
				return n, true
			}
		}
	}
	return 0, false
}

func firstEnvBool(keys ...string) (bool, bool) {
	for _, k := range keys {
		if raw := strings.TrimSpace(os.Getenv(k)); raw != "" {
			if b, err := strconv.ParseBool(raw); err == nil {
				return b, true
			}
		}
	}
	return false, false
}
