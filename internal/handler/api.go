package handler

import (
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/pkg/bind"
	"rengari-admin-gin/internal/pkg/response"
	"rengari-admin-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type APIHandler struct {
	apiService *service.APIService
}

func NewAPIHandler(apiService *service.APIService) *APIHandler {
	return &APIHandler{apiService: apiService}
}

func (h *APIHandler) Add(c *gin.Context) {
	var req dto.APIAddRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.apiService.Create(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *APIHandler) ListPage(c *gin.Context) {
	var req dto.APIListPageRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.apiService.ListPage(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *APIHandler) Detail(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.apiService.Detail(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *APIHandler) Edit(c *gin.Context) {
	var req dto.APIEditRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.apiService.Update(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *APIHandler) Delete(c *gin.Context) {
	var req dto.BasePrimaryKeyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.apiService.Remove(c.Request.Context(), req.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *APIHandler) ListEnabled(c *gin.Context) {
	res, err := h.apiService.ListEnabled(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}
