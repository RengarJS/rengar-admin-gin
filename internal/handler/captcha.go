package handler

import (
	"rengari-admin-gin/internal/dto"
	"rengari-admin-gin/internal/pkg/bind"
	"rengari-admin-gin/internal/pkg/response"
	"rengari-admin-gin/internal/service"

	"github.com/gin-gonic/gin"
)

type CaptchaHandler struct {
	captchaService *service.CaptchaService
}

func NewCaptchaHandler(captchaService *service.CaptchaService) *CaptchaHandler {
	return &CaptchaHandler{captchaService: captchaService}
}

func (h *CaptchaHandler) Generate(c *gin.Context) {
	res, err := h.captchaService.Generate(c.Request.Context())
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}

func (h *CaptchaHandler) Verify(c *gin.Context) {
	var req dto.CaptchaVerifyRequest
	if err := bind.JSON(c, &req); err != nil {
		response.ValidationError(c)
		return
	}
	res, err := h.captchaService.Verify(c.Request.Context(), &req)
	if err != nil {
		response.HandleError(c, err)
		return
	}
	response.Success(c, res)
}
