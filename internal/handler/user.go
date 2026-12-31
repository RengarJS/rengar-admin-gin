package handler

import (
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/pkg/bind"
	"rengari-admin-gin/internal/pkg/response"
	"rengari-admin-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userService *service.UserService
}

func NewUserHandler(userService *service.UserService) *UserHandler {
	return &UserHandler{userService: userService}
}

func (h *UserHandler) Add(c *gin.Context) {
	var req dto.UserAddRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.userService.Create(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) ListPage(c *gin.Context) {
	var req dto.UserListPageRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.userService.ListPage(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) Detail(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.userService.Detail(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) Edit(c *gin.Context) {
	var req dto.UserEditRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.userService.Update(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) ChangePassword(c *gin.Context) {
	var req dto.UserPasswordRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.userService.ChangePassword(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *UserHandler) Delete(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.userService.Remove(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}
