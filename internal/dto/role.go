package dto

import "rengari-admin-gin/internal/constant"

type RoleAddRequest struct {
	Name   string           `json:"name" binding:"required,min=2,max=20"`
	Status *constant.Status `json:"status"`
	Sort   *int             `json:"sort"`
}

type RoleEditRequest struct {
	ID     int              `json:"id" binding:"required"`
	Name   string           `json:"name" binding:"required,min=2,max=20"`
	Status *constant.Status `json:"status"`
	Sort   *int             `json:"sort"`
}

type RoleListPageRequest struct {
	BasePageRequest
	Name *string `json:"name"`
}

type RoleConfigMenuRequest struct {
	ID      int    `json:"id" binding:"required"`
	MenuIDs *[]int `json:"menuIds" binding:"required"`
}

type RoleAPIItem struct {
	Method string `json:"method" binding:"required,min=3,max=16"`
	Path   string `json:"path" binding:"required,min=1,max=200"`
}

type RoleConfigAPIRequest struct {
	ID   int            `json:"id" binding:"required"`
	APIs *[]RoleAPIItem `json:"apis" binding:"required,dive"`
}

type RoleDetailResponse struct {
	ID     int             `json:"id"`
	Name   string          `json:"name"`
	Status constant.Status `json:"status"`
	Sort   int             `json:"sort"`
	TimeFields
}
