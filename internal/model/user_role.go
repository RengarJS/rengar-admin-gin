package model

type UserRole struct {
	BaseModel
	UserID int `gorm:"column:user_id;not null"`
	RoleID int `gorm:"column:role_id;not null"`
}

func (UserRole) TableName() string {
	return "users_roles"
}
