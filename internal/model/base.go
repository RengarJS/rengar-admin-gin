package model

import "time"

// BaseModel 公共基础模型，与 FastAPI / sql/rengar_admin.sql 字段保持 1:1 一致
type BaseModel struct {
	ID        int       `gorm:"column:id;primaryKey;autoIncrement"`
	CreatedAt time.Time `gorm:"column:created_at;not null;autoCreateTime"`
	UpdatedAt time.Time `gorm:"column:updated_at;not null;autoUpdateTime"`
}
