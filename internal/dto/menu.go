package dto

import "rengari-admin-gin/internal/constant"

type MenuAddRequest struct {
	Name     string            `json:"name" binding:"required,max=50"`
	Sort     *int              `json:"sort"`
	Status   *constant.Status  `json:"status"`
	Type     constant.MenuType `json:"type" binding:"required"`
	ParentID *int              `json:"parentId" binding:"required"`
}

type MenuEditRequest struct {
	ID       int               `json:"id" binding:"required"`
	Name     string            `json:"name" binding:"required,max=50"`
	Sort     *int              `json:"sort"`
	Status   *constant.Status  `json:"status"`
	Type     constant.MenuType `json:"type" binding:"required"`
	ParentID *int              `json:"parentId" binding:"required"`
}

type MenuButtonListRequest struct {
	ParentID *int `json:"parentId" binding:"required"`
}

type MenuButtonListResponse struct {
	ID       int               `json:"id"`
	Name     string            `json:"name"`
	Sort     int               `json:"sort"`
	Status   constant.Status   `json:"status"`
	Type     constant.MenuType `json:"type"`
	ParentID int               `json:"parentId"`
	Code     string            `json:"code"`
	TimeFields
}

type MenuTreeResponse struct {
	ID       int                 `json:"id"`
	Name     string              `json:"name"`
	Sort     int                 `json:"sort"`
	Status   constant.Status     `json:"status"`
	Type     constant.MenuType   `json:"type"`
	ParentID int                 `json:"parentId"`
	Code     string              `json:"code"`
	Children []*MenuTreeResponse `json:"children,omitempty"`
	TimeFields
}

type MenuDetailResponse struct {
	ID       int               `json:"id"`
	Name     string            `json:"name"`
	Sort     int               `json:"sort"`
	Status   constant.Status   `json:"status"`
	Type     constant.MenuType `json:"type"`
	ParentID int               `json:"parentId"`
	TimeFields
}
