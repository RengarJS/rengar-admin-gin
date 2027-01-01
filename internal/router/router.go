package router

import (
	"net/http"
	"sort"

	"rengari-admin-gin/internal/database"
	"rengari-admin-gin/internal/handler"
	"rengari-admin-gin/internal/middleware"
	"rengari-admin-gin/internal/pkg/response"
	tokenutil "rengari-admin-gin/internal/pkg/token"
	"rengari-admin-gin/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// RouteMeta 受 CheckAPI 保护的接口元数据（供 sync_api 增量同步到 apis 表使用）
type RouteMeta struct {
	Name   string
	Group  string
	Method string
	Path   string
}

// Dependencies 路由依赖集合
type Dependencies struct {
	DB           *gorm.DB
	Redis        *database.RedisClient
	TokenManager *tokenutil.Manager
}

// New 创建并配置 Gin Engine，同时返回受控接口列表
func New(mode string, deps Dependencies) (*gin.Engine, []RouteMeta) {
	gin.SetMode(mode)

	r := gin.New()
	r.Use(gin.Logger(), middleware.Recovery(), middleware.CORS())

	r.NoRoute(func(c *gin.Context) {
		response.Fail(c, http.StatusNotFound, "Not Found")
	})
	r.NoMethod(func(c *gin.Context) {
		response.Fail(c, http.StatusMethodNotAllowed, "Method Not Allowed")
	})

	// Services
	captchaService := service.NewCaptchaService(deps.Redis)
	passwordCryptoService := service.NewPasswordCryptoService(deps.Redis)
	authService := service.NewAuthService(deps.DB, deps.TokenManager, captchaService, passwordCryptoService)
	userService := service.NewUserService(deps.DB, deps.TokenManager, passwordCryptoService)
	roleService := service.NewRoleService(deps.DB)
	menuService := service.NewMenuService(deps.DB)
	apiService := service.NewAPIService(deps.DB)

	// Handlers
	captchaHandler := handler.NewCaptchaHandler(captchaService)
	authHandler := handler.NewAuthHandler(authService)
	userHandler := handler.NewUserHandler(userService)
	roleHandler := handler.NewRoleHandler(roleService)
	menuHandler := handler.NewMenuHandler(menuService)
	apiHandler := handler.NewAPIHandler(apiService)

	// Auth & RBAC middleware
	authMW := middleware.NewAuthMiddleware(deps.DB, deps.TokenManager)

	protectedRoutes := make([]RouteMeta, 0, 32)
	addProtected := func(g *gin.RouterGroup, method, relPath, groupName, summary string, h gin.HandlerFunc) {
		g.Handle(method, relPath, h)
		fullPath := g.BasePath() + relPath
		protectedRoutes = append(protectedRoutes, RouteMeta{
			Name:   summary,
			Group:  groupName,
			Method: method,
			Path:   fullPath,
		})
	}

	// 1. 验证码（公开）
	captchaGroup := r.Group("/captcha")
	{
		captchaGroup.POST("/generate", captchaHandler.Generate)
		captchaGroup.POST("/verify", captchaHandler.Verify)
	}

	// 2. 授权（public-key/login 公开；detail/logout/password 仅校验登录态）
	authGroup := r.Group("/auth")
	{
		authGroup.POST("/public-key", authHandler.PublicKey)
		authGroup.POST("/login", authHandler.Login)
		authAuthed := authGroup.Group("", authMW.AuthRequired())
		{
			authAuthed.POST("/detail", authHandler.Detail)
			authAuthed.POST("/logout", authHandler.Logout)
			authAuthed.POST("/password", authHandler.ChangePassword)
		}
	}

	// 3. 用户管理（RBAC）
	userGroup := r.Group("/user", authMW.AuthRequired(), authMW.CheckAPI())
	{
		addProtected(userGroup, http.MethodPost, "/add", "用户", "新增用户", userHandler.Add)
		addProtected(userGroup, http.MethodPost, "/list/page", "用户", "用户列表", userHandler.ListPage)
		addProtected(userGroup, http.MethodPost, "/detail", "用户", "用户详情", userHandler.Detail)
		addProtected(userGroup, http.MethodPost, "/edit", "用户", "更新用户", userHandler.Edit)
		addProtected(userGroup, http.MethodPost, "/password", "用户", "修改密码", userHandler.ChangePassword)
		addProtected(userGroup, http.MethodPost, "/delete", "用户", "删除用户", userHandler.Delete)
	}

	// 4. 角色管理（RBAC）
	roleGroup := r.Group("/role", authMW.AuthRequired(), authMW.CheckAPI())
	{
		addProtected(roleGroup, http.MethodPost, "/add", "角色", "新增角色", roleHandler.Add)
		addProtected(roleGroup, http.MethodPost, "/list/page", "角色", "角色列表", roleHandler.ListPage)
		addProtected(roleGroup, http.MethodPost, "/list/enabled", "角色", "获取已启用角色列表", roleHandler.ListEnabled)
		addProtected(roleGroup, http.MethodPost, "/config", "角色", "角色配置菜单", roleHandler.ConfigMenu)
		addProtected(roleGroup, http.MethodPost, "/config/detail", "角色", "获取角色配置详情", roleHandler.ConfigDetail)
		addProtected(roleGroup, http.MethodPost, "/api/config", "角色", "角色配置接口", roleHandler.ConfigAPIs)
		addProtected(roleGroup, http.MethodPost, "/api/config/detail", "角色", "获取角色接口配置详情", roleHandler.ConfigAPIsDetail)
		addProtected(roleGroup, http.MethodPost, "/detail", "角色", "角色详情", roleHandler.Detail)
		addProtected(roleGroup, http.MethodPost, "/edit", "角色", "更新角色", roleHandler.Edit)
		addProtected(roleGroup, http.MethodPost, "/delete", "角色", "删除角色", roleHandler.Delete)
	}

	// 5. 菜单管理（RBAC）
	menuGroup := r.Group("/menu", authMW.AuthRequired(), authMW.CheckAPI())
	{
		addProtected(menuGroup, http.MethodPost, "/add", "菜单", "新增菜单", menuHandler.Add)
		addProtected(menuGroup, http.MethodPost, "/tree", "菜单", "菜单树", menuHandler.Tree)
		addProtected(menuGroup, http.MethodPost, "/edit", "菜单", "更新菜单", menuHandler.Edit)
		addProtected(menuGroup, http.MethodPost, "/detail", "菜单", "菜单详情", menuHandler.Detail)
		addProtected(menuGroup, http.MethodPost, "/delete", "菜单", "删除菜单", menuHandler.Delete)
		addProtected(menuGroup, http.MethodPost, "/button/list", "菜单", "根据菜单ID查询子按钮", menuHandler.ButtonList)
		addProtected(menuGroup, http.MethodPost, "/button/tree/enabled", "菜单", "获取已启用的菜单按钮树", menuHandler.ButtonTreeEnabled)
	}

	// 6. 接口管理（RBAC）
	apiGroup := r.Group("/api", authMW.AuthRequired(), authMW.CheckAPI())
	{
		addProtected(apiGroup, http.MethodPost, "/add", "接口", "新增接口", apiHandler.Add)
		addProtected(apiGroup, http.MethodPost, "/list/page", "接口", "接口列表", apiHandler.ListPage)
		addProtected(apiGroup, http.MethodPost, "/detail", "接口", "接口详情", apiHandler.Detail)
		addProtected(apiGroup, http.MethodPost, "/edit", "接口", "更新接口", apiHandler.Edit)
		addProtected(apiGroup, http.MethodPost, "/delete", "接口", "删除接口", apiHandler.Delete)
		addProtected(apiGroup, http.MethodPost, "/list/enabled", "接口", "获取启用的接口", apiHandler.ListEnabled)
	}

	sort.Slice(protectedRoutes, func(i, j int) bool {
		if protectedRoutes[i].Group != protectedRoutes[j].Group {
			return protectedRoutes[i].Group < protectedRoutes[j].Group
		}
		if protectedRoutes[i].Path != protectedRoutes[j].Path {
			return protectedRoutes[i].Path < protectedRoutes[j].Path
		}
		return protectedRoutes[i].Method < protectedRoutes[j].Method
	})

	return r, protectedRoutes
}
