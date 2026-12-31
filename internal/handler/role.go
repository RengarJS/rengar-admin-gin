package handler

import (
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/pkg/bind"
	"rengari-admin-gin/internal/pkg/response"
	"rengari-admin-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type RoleHandler struct {
	roleService *service.RoleService
}

func NewRoleHandler(roleService *service.RoleService) *RoleHandler {
	return &RoleHandler{roleService: roleService}
}

func (h *RoleHandler) Add(c *gin.Context) {
	var req dto.RoleAddRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.Add(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) ListPage(c *gin.Context) {
	var req dto.RoleListPageRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.ListPage(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) ListEnabled(c *gin.Context) {
	res, err := h.roleService.ListEnabled(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) ConfigMenu(c *gin.Context) {
	var req dto.RoleConfigMenuRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.ConfigMenu(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) ConfigDetail(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.ConfigDetail(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) ConfigAPIs(c *gin.Context) {
	var req dto.RoleConfigAPIRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.ConfigAPIs(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) ConfigAPIsDetail(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.ConfigAPIsDetail(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) Detail(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.Detail(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) Edit(c *gin.Context) {
	var req dto.RoleEditRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.Update(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *RoleHandler) Delete(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.roleService.Remove(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}
