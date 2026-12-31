package model

import "rengari-admin-gin/internal/constant"

type API struct {
	BaseModel
	Name   string          `gorm:"column:name;type:varchar(50);not null"`
	Group  string          `gorm:"column:group;type:varchar(50);not null;default:'默认分组'"`
	Method string          `gorm:"column:method;type:varchar(16);not null;default:'POST';uniqueIndex:uq_apis_method_path,priority:1"`
	Path   string          `gorm:"column:path;type:varchar(200);not null;uniqueIndex:uq_apis_method_path,priority:2"`
	Status constant.Status `gorm:"column:status;type:enum('disabled','enabled');not null;default:'enabled'"`
}

func (API) TableName() string {
	return "apis"
}
