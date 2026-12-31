package middleware

import (
	"log"
	"net/http"
	"runtime/debug"

	"rengari-admin-gin/internal/pkg/response"

	"github.com/gin-gonic/gin"
)

// Recovery 捕获未处理 panic，统一返回 HTTP 500 与标准 ApiResponse
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic recovered: %v\n%s", err, string(debug.Stack()))
				response.Fail(c, http.StatusInternalServerError, "内部服务器错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
