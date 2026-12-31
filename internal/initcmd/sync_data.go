package initcmd

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"rengari-admin-gin/internal/config"

	_ "github.com/go-sql-driver/mysql"
)

// SyncData 执行 sql/rengar_admin.sql 同步数据库表结构与初始数据（具破坏性，会 DROP 同名表）
func SyncData(cfg *config.Config) error {
	sqlPath := filepath.Join(config.FindProjectRoot(), "sql", "rengar_admin.sql")
	content, err := os.ReadFile(sqlPath)
	if err != nil {
		return fmt.Errorf("read sql file %s: %w", sqlPath, err)
	}

	fmt.Printf("开始同步初始化 SQL 数据: %s\n", sqlPath)

	dsn := cfg.Database.DSN() + "&multiStatements=true"
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping mysql: %w", err)
	}

	if _, err := db.Exec(string(content)); err != nil {
		return fmt.Errorf("exec sql: %w", err)
	}

	fmt.Println("数据库初始化数据同步完成！")
	return nil
}
