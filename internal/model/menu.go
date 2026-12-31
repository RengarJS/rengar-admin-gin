package model

import "rengari-admin-gin/internal/constant"

type Menu struct {
	BaseModel
	Name     string            `gorm:"column:name;type:varchar(50);not null"`
	Sort     int               `gorm:"column:sort;not null;default:1"`
	Status   constant.Status   `gorm:"column:status;type:enum('disabled','enabled');not null;default:'enabled'"`
	Type     constant.MenuType `gorm:"column:type;type:enum('menu','button');not null"`
	ParentID int               `gorm:"column:parent_id;not null"`
	Code     string            `gorm:"column:code;type:varchar(50);uniqueIndex;not null"`
}

func (Menu) TableName() string {
	return "menus"
}
