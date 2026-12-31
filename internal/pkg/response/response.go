package response

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
)

const (
	SuccessCode    = "000000"
	SuccessMessage = "success"
	FailCode       = "-1"
	UnauthCode     = "401"
	UnauthMessage  = "unauthorized"
)

// ApiResponse 统一响应结构，data 字段始终输出（null 时保留），与 FastAPI 保持 1:1 一致
type ApiResponse struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// AppError 业务异常（携带 HTTP 状态码与提示信息）
type AppError struct {
	StatusCode int
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

func NewError(statusCode int, message string) *AppError {
	return &AppError{
		StatusCode: statusCode,
		Message:    message,
	}
}

func BadRequest(message string) *AppError {
	return NewError(http.StatusBadRequest, message)
}

func Unauthorized(message string) *AppError {
	return NewError(http.StatusUnauthorized, message)
}

func Forbidden(message string) *AppError {
	return NewError(http.StatusForbidden, message)
}

func NotFound(message string) *AppError {
	return NewError(http.StatusNotFound, message)
}

func InternalError(message string) *AppError {
	return NewError(http.StatusInternalServerError, message)
}

func Success(c *gin.Context, data any) {
	c.JSON(http.StatusOK, ApiResponse{
		Code:    SuccessCode,
		Message: SuccessMessage,
		Data:    data,
	})
}

func Fail(c *gin.Context, statusCode int, message string) {
	if statusCode == http.StatusUnauthorized {
		Unauth(c)
		return
	}
	c.JSON(statusCode, ApiResponse{
		Code:    FailCode,
		Message: message,
		Data:    nil,
	})
}

func Unauth(c *gin.Context) {
	c.JSON(http.StatusUnauthorized, ApiResponse{
		Code:    UnauthCode,
		Message: UnauthMessage,
		Data:    nil,
	})
}

func ValidationError(c *gin.Context) {
	Fail(c, http.StatusBadRequest, "请求参数验证失败")
}

// HandleError 将 service 层返回的 error 统一输出为对应 HTTP 状态码的 ApiResponse
func HandleError(c *gin.Context, err error) {
	if err == nil {
		return
	}
	var appErr *AppError
	if errors.As(err, &appErr) {
		Fail(c, appErr.StatusCode, appErr.Message)
		return
	}
	Fail(c, http.StatusInternalServerError, "内部服务器错误")
}
