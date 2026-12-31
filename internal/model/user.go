package model

import "rengari-admin-gin/internal/constant"

type User struct {
	BaseModel
	Username string          `gorm:"column:username;type:varchar(20);uniqueIndex;not null"`
	Password string          `gorm:"column:password;type:varchar(128);not null"`
	Status   constant.Status `gorm:"column:status;type:enum('disabled','enabled');not null;default:'enabled'"`
}

func (User) TableName() string {
	return "users"
}
