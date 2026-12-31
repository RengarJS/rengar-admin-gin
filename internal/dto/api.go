package dto

import "rengari-admin-gin/internal/constant"

type APIAddRequest struct {
	Name   string           `json:"name" binding:"required,max=50"`
	Group  *string          `json:"group" binding:"omitempty,min=1,max=50"`
	Method *string          `json:"method" binding:"omitempty,min=3,max=16"`
	Path   string           `json:"path" binding:"required,min=1,max=200"`
	Status *constant.Status `json:"status"`
}

type APIEditRequest struct {
	ID     int              `json:"id" binding:"required"`
	Name   string           `json:"name" binding:"required,max=50"`
	Group  *string          `json:"group" binding:"omitempty,min=1,max=50"`
	Method *string          `json:"method" binding:"omitempty,min=3,max=16"`
	Path   string           `json:"path" binding:"required,min=1,max=200"`
	Status *constant.Status `json:"status"`
}

type APIListPageRequest struct {
	BasePageRequest
	Name   *string          `json:"name"`
	Group  *string          `json:"group"`
	Method *string          `json:"method"`
	Path   *string          `json:"path"`
	Status *constant.Status `json:"status"`
}

type APIDetailResponse struct {
	ID     int             `json:"id"`
	Name   string          `json:"name"`
	Group  string          `json:"group"`
	Method string          `json:"method"`
	Path   string          `json:"path"`
	Status constant.Status `json:"status"`
	TimeFields
}
