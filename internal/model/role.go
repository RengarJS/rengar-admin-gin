package model

import "rengari-admin-gin/internal/constant"

type Role struct {
	BaseModel
	Name    string          `gorm:"column:name;type:varchar(20);uniqueIndex;not null"`
	Status  constant.Status `gorm:"column:status;type:enum('disabled','enabled');not null;default:'enabled'"`
	Sort    int             `gorm:"column:sort;not null;default:1"`
	IsAdmin bool            `gorm:"column:is_admin;not null;default:false"`
}

func (Role) TableName() string {
	return "roles"
}
