package dto

import "time"

type BasePrimaryKeyRequest struct {
	ID int `json:"id" binding:"required"`
}

type BasePageRequest struct {
	Current int `json:"current" binding:"required,min=1"`
	Size    int `json:"size" binding:"required,min=1"`
}

type TimeFields struct {
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
