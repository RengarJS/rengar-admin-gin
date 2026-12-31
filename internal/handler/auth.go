package handler

import (
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/middleware"
	"rengari-admin-gin/internal/pkg/bind"
	"rengari-admin-gin/internal/pkg/response"
	"rengari-admin-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) PublicKey(c *gin.Context) {
	res, err := h.authService.GetPublicKey(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.AuthLoginRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.authService.Login(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *AuthHandler) Detail(c *gin.Context) {
	currentUser, ok := middleware.GetCurrentUser(c)
	if !ok {
		response.Unauth(c)
		return
	}
	res, err := h.authService.Detail(c.Request.Context(), currentUser.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *AuthHandler) Logout(c *gin.Context) {
	currentUser, ok := middleware.GetCurrentUser(c)
	if !ok {
		response.Unauth(c)
		return
	}
	okRes, err := h.authService.Logout(c.Request.Context(), currentUser.ID)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, okRes)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	currentUser, ok := middleware.GetCurrentUser(c)
	if !ok {
		response.Unauth(c)
		return
	}
	var req dto.AuthPasswordRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	okRes, err := h.authService.ChangePassword(c.Request.Context(), currentUser.ID, &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, okRes)
}
