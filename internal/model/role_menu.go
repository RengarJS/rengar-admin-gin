package model

type RoleMenu struct {
	BaseModel
	RoleID int `gorm:"column:role_id;not null"`
	MenuID int `gorm:"column:menu_id;not null"`
}

func (RoleMenu) TableName() string {
	return "roles_menus"
}
