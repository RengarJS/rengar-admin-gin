package model

type RoleAPI struct {
	BaseModel
	RoleID    int    `gorm:"column:role_id;not null;index:idx_roles_apis_role_id;uniqueIndex:uq_roles_apis_role_method_path,priority:1"`
	APIMethod string `gorm:"column:api_method;type:varchar(16);not null;default:'POST';uniqueIndex:uq_roles_apis_role_method_path,priority:2"`
	APIPath   string `gorm:"column:api_path;type:varchar(200);not null;uniqueIndex:uq_roles_apis_role_method_path,priority:3"`
}

func (RoleAPI) TableName() string {
	return "roles_apis"
}
