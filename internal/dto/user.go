package dto

import "rengari-admin-gin/internal/constant"

type UserAddRequest struct {
	Username string           `json:"username" binding:"required,min=3,max=20"`
	Password string           `json:"password" binding:"required,min=6,max=128"`
	Status   *constant.Status `json:"status"`
	RoleIDs  []int            `json:"roleIds"`
}

type UserEditRequest struct {
	ID       int              `json:"id" binding:"required"`
	Username *string          `json:"username" binding:"omitempty,min=3,max=20"`
	Status   *constant.Status `json:"status"`
	RoleIDs  []int            `json:"roleIds"`
}

type UserPasswordRequest struct {
	ID              int    `json:"id" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required,min=6,max=128"`
	ConfirmPassword string `json:"confirmPassword" binding:"required,min=6,max=128,eqfield=NewPassword"`
}

type UserListPageRequest struct {
	BasePageRequest
	Username *string `json:"username"`
}

type UserPageListItem struct {
	ID       int             `json:"id"`
	Username string          `json:"username"`
	Status   constant.Status `json:"status"`
	TimeFields
}

type UserDetailResponse struct {
	ID       int             `json:"id"`
	Username string          `json:"username"`
	Status   constant.Status `json:"status"`
	RoleIDs  []int           `json:"roleIds"`
	TimeFields
}
