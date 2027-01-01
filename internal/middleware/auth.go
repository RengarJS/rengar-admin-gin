package middleware

import (
	"errors"
	"net/http"
	"strings"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/model"
	"rengari-admin-gin/internal/pkg/response"
	tokenutil "rengari-admin-gin/internal/pkg/token"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

const currentUserContextKey = "current_user"

// UserInfo 认证后的当前用户信息
type UserInfo struct {
	ID       int
	Username string
	Token    string
}

// GetCurrentUser 从 Gin Context 读取当前登录用户
func GetCurrentUser(c *gin.Context) (*UserInfo, bool) {
	v, ok := c.Get(currentUserContextKey)
	if !ok {
		return nil, false
	}
	u, ok := v.(*UserInfo)
	return u, ok
}

// AuthMiddleware 认证与 RBAC 鉴权中间件集合
type AuthMiddleware struct {
	db           *gorm.DB
	tokenManager *tokenutil.Manager
}

func NewAuthMiddleware(db *gorm.DB, tokenManager *tokenutil.Manager) *AuthMiddleware {
	return &AuthMiddleware{
		db:           db,
		tokenManager: tokenManager,
	}
}

// AuthRequired 对应 FastAPI 的 get_current_user：验证 Bearer Token、Redis 会话与用户启用状态
func (m *AuthMiddleware) AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
		if authHeader == "" {
			response.Unauth(c)
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Unauth(c)
			c.Abort()
			return
		}
		token := strings.TrimSpace(parts[1])

		payload, err := m.tokenManager.VerifyToken(c.Request.Context(), token)
		if err != nil {
			response.Unauth(c)
			c.Abort()
			return
		}

		var user model.User
		if err := m.db.WithContext(c.Request.Context()).First(&user, payload.ID).Error; err != nil {
			response.Unauth(c)
			c.Abort()
			return
		}

		if user.Status == constant.StatusDisabled {
			response.Unauth(c)
			c.Abort()
			return
		}

		c.Set(currentUserContextKey, &UserInfo{
			ID:       payload.ID,
			Username: payload.Username,
			Token:    token,
		})
		c.Next()
	}
}

// CheckAPI 对应 FastAPI 的 check_api：默认拒绝的「角色 -> 接口 (method + path)」RBAC 鉴权
func (m *AuthMiddleware) CheckAPI() gin.HandlerFunc {
	return func(c *gin.Context) {
		currentUser, ok := GetCurrentUser(c)
		if !ok {
			response.Unauth(c)
			c.Abort()
			return
		}

		apiPath := c.FullPath()
		if apiPath == "" {
			response.Fail(c, http.StatusForbidden, "接口未纳入接口管理，拒绝访问")
			c.Abort()
			return
		}
		apiMethod := strings.ToUpper(c.Request.Method)

		ctx := c.Request.Context()

		var userRoleIDs []int
		if err := m.db.WithContext(ctx).
			Model(&model.UserRole{}).
			Where("user_id = ?", currentUser.ID).
			Pluck("role_id", &userRoleIDs).Error; err != nil {
			response.Fail(c, http.StatusInternalServerError, "内部服务器错误")
			c.Abort()
			return
		}
		if len(userRoleIDs) == 0 {
			response.Fail(c, http.StatusForbidden, "用户未分配角色，无权访问")
			c.Abort()
			return
		}

		var enabledRoles []model.Role
		if err := m.db.WithContext(ctx).
			Where("id IN ? AND status = ?", userRoleIDs, constant.StatusEnabled).
			Find(&enabledRoles).Error; err != nil {
			response.Fail(c, http.StatusInternalServerError, "内部服务器错误")
			c.Abort()
			return
		}
		if len(enabledRoles) == 0 {
			response.Fail(c, http.StatusForbidden, "用户未分配可用角色，无权访问")
			c.Abort()
			return
		}

		// 超级管理员直接放行
		enabledRoleIDs := make([]int, 0, len(enabledRoles))
		for _, role := range enabledRoles {
			if role.IsAdmin {
				c.Next()
				return
			}
			enabledRoleIDs = append(enabledRoleIDs, role.ID)
		}

		// 按 (method, path) 查找接口定义：未入表默认拒绝（403）
		var apiRecord model.API
		err := m.db.WithContext(ctx).
			Where("method = ? AND path = ?", apiMethod, apiPath).
			First(&apiRecord).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			response.Fail(c, http.StatusForbidden, "接口未纳入接口管理，拒绝访问")
			c.Abort()
			return
		}
		if err != nil {
			response.Fail(c, http.StatusInternalServerError, "内部服务器错误")
			c.Abort()
			return
		}

		if apiRecord.Status == constant.StatusDisabled {
			response.Fail(c, http.StatusForbidden, "该接口已被禁用")
			c.Abort()
			return
		}

		var count int64
		if err := m.db.WithContext(ctx).
			Model(&model.RoleAPI{}).
			Where("role_id IN ? AND api_method = ? AND api_path = ?", enabledRoleIDs, apiMethod, apiPath).
			Limit(1).
			Count(&count).Error; err != nil {
			response.Fail(c, http.StatusInternalServerError, "内部服务器错误")
			c.Abort()
			return
		}
		if count == 0 {
			response.Fail(c, http.StatusForbidden, "用户无权访问该接口")
			c.Abort()
			return
		}

		c.Next()
	}
}
