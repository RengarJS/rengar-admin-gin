package router

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"rengari-admin-gin/internal/config"
	"rengari-admin-gin/internal/database"
	"rengari-admin-gin/internal/model"
	rsacrypto "rengari-admin-gin/internal/pkg/crypto"
	jwtutil "rengari-admin-gin/internal/pkg/jwt"

	"github.com/gin-gonic/gin"
)

type apiResp struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data"`
}

func doJSON(t *testing.T, engine *gin.Engine, path string, token string, body any) (int, apiResp) {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}
	req := httptest.NewRequest(http.MethodPost, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	var resp apiResp
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response for %s (status=%d, body=%s): %v", path, rec.Code, rec.Body.String(), err)
	}
	return rec.Code, resp
}

func TestFullAPIContractIntegration(t *testing.T) {
	if os.Getenv("RUN_INTEGRATION_TESTS") != "1" {
		t.Skip("set RUN_INTEGRATION_TESTS=1 to run full MySQL+Redis API contract integration tests")
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	db, err := database.NewMySQL(cfg.Database)
	if err != nil {
		t.Fatalf("connect mysql: %v", err)
	}
	redisClient := database.NewRedis(cfg.Redis)
	defer redisClient.Close()

	ctx := context.Background()
	if err := redisClient.Ping(ctx); err != nil {
		t.Fatalf("ping redis: %v", err)
	}
	jwtManager, err := jwtutil.NewManager(cfg.JWT, redisClient)
	if err != nil {
		t.Fatalf("new jwt manager: %v", err)
	}

	engine, _ := New(gin.TestMode, Dependencies{
		DB:         db,
		Redis:      redisClient,
		JWTManager: jwtManager,
	})

	suffix := fmt.Sprintf("%d", time.Now().UnixNano()%1000000)

	encryptPwd := func(plain string) string {
		t.Helper()
		status, resp := doJSON(t, engine, "/auth/public-key", "", nil)
		if status != http.StatusOK || resp.Code != "000000" {
			t.Fatalf("auth/public-key failed: status=%d resp=%+v", status, resp)
		}
		var pkData struct {
			PublicKey string `json:"publicKey"`
		}
		if err := json.Unmarshal(resp.Data, &pkData); err != nil || pkData.PublicKey == "" {
			t.Fatalf("invalid public key data: %s", string(resp.Data))
		}
		cipher, err := rsacrypto.EncryptOAEP(plain, pkData.PublicKey)
		if err != nil {
			t.Fatalf("encrypt password failed: %v", err)
		}
		return cipher
	}

	// Helper: solve slider captcha via Redis stored coordinate + login
	loginAs := func(username, pwd string) string {
		t.Helper()
		status, resp := doJSON(t, engine, "/captcha/generate", "", nil)
		if status != http.StatusOK || resp.Code != "000000" {
			t.Fatalf("captcha generate failed: status=%d resp=%+v", status, resp)
		}
		var genData struct {
			CaptchaID string `json:"captchaId"`
		}
		if err := json.Unmarshal(resp.Data, &genData); err != nil || genData.CaptchaID == "" {
			t.Fatalf("invalid captcha generate data: %s", string(resp.Data))
		}
		raw, ok, err := redisClient.Get(ctx, "captcha:"+genData.CaptchaID)
		if err != nil || !ok {
			t.Fatalf("captcha not stored in redis: ok=%v err=%v", ok, err)
		}
		var stored struct {
			X float64 `json:"x"`
		}
		_ = json.Unmarshal([]byte(raw), &stored)

		// Verify with snake_case captcha_id to also test dual naming
		status, resp = doJSON(t, engine, "/captcha/verify", "", map[string]any{
			"captcha_id": genData.CaptchaID,
			"x":          stored.X,
			"duration":   450,
			"trail": []map[string]any{
				{"x": 0, "y": 0, "t": 0},
				{"x": stored.X / 2, "y": 1, "t": 200},
				{"x": stored.X, "y": 0, "t": 450},
			},
		})
		if status != http.StatusOK || resp.Code != "000000" {
			t.Fatalf("captcha verify failed: status=%d resp=%+v", status, resp)
		}
		var verData struct {
			CaptchaToken string `json:"captchaToken"`
		}
		_ = json.Unmarshal(resp.Data, &verData)

		status, resp = doJSON(t, engine, "/auth/login", "", map[string]any{
			"username":      username,
			"password":      encryptPwd(pwd),
			"captcha_token": verData.CaptchaToken,
		})
		if status != http.StatusOK || resp.Code != "000000" {
			t.Fatalf("login failed for %s: status=%d resp=%+v", username, status, resp)
		}
		var loginData struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(resp.Data, &loginData)
		if loginData.Token == "" {
			t.Fatalf("empty token")
		}
		return loginData.Token
	}

	// 1. Unauthenticated request must return HTTP 401 + code "401" + message "unauthorized"
	status, resp := doJSON(t, engine, "/auth/detail", "", nil)
	if status != http.StatusUnauthorized || resp.Code != "401" || resp.Message != "unauthorized" {
		t.Fatalf("expected 401 unauth, got status=%d resp=%+v", status, resp)
	}

	// 2. Admin login + /auth/detail
	adminToken := loginAs("admin", "admin@2027")
	defer func() {
		_, _ = doJSON(t, engine, "/auth/logout", adminToken, nil)
	}()

	status, resp = doJSON(t, engine, "/auth/detail", adminToken, nil)
	if status != http.StatusOK || resp.Code != "000000" {
		t.Fatalf("auth detail failed: %d %+v", status, resp)
	}

	// 3. Role CRUD + admin role protection + menu/api config
	roleName := "ginrole" + suffix
	t.Cleanup(func() {
		var r model.Role
		if db.Where("name = ?", roleName).First(&r).Error == nil {
			db.Where("role_id = ?", r.ID).Delete(&model.RoleMenu{})
			db.Where("role_id = ?", r.ID).Delete(&model.RoleAPI{})
			db.Where("role_id = ?", r.ID).Delete(&model.UserRole{})
			db.Delete(&r)
		}
	})

	status, resp = doJSON(t, engine, "/role/add", adminToken, map[string]any{"name": roleName, "status": 1, "sort": 9})
	if status != http.StatusOK || resp.Code != "000000" {
		t.Fatalf("role add failed: %d %+v", status, resp)
	}

	var testRole model.Role
	if err := db.Where("name = ?", roleName).First(&testRole).Error; err != nil {
		t.Fatalf("query created role: %v", err)
	}

	// Admin role cannot be modified or deleted
	status, _ = doJSON(t, engine, "/role/edit", adminToken, map[string]any{"id": 1, "name": "hacked", "status": 1, "sort": 1})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 editing admin role, got %d", status)
	}
	status, _ = doJSON(t, engine, "/role/delete", adminToken, map[string]any{"id": 1})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting admin role, got %d", status)
	}

	// Role detail / list / enabled / edit / config menu / config api
	for _, tc := range []struct {
		path string
		body any
	}{
		{"/role/list/page", map[string]any{"current": 1, "size": 10, "name": roleName}},
		{"/role/list/enabled", nil},
		{"/role/detail", map[string]any{"id": testRole.ID}},
		{"/role/edit", map[string]any{"id": testRole.ID, "name": roleName, "status": 1, "sort": 10}},
		{"/role/config", map[string]any{"id": testRole.ID, "menuIds": []int{1, 2}}},
		{"/role/config/detail", map[string]any{"id": testRole.ID}},
		{"/role/api/config", map[string]any{"id": testRole.ID, "apis": []map[string]any{{"method": "post", "path": "/role/list/enabled"}}}},
		{"/role/api/config/detail", map[string]any{"id": testRole.ID}},
	} {
		st, rp := doJSON(t, engine, tc.path, adminToken, tc.body)
		if st != http.StatusOK || rp.Code != "000000" {
			t.Fatalf("%s failed: status=%d resp=%+v", tc.path, st, rp)
		}
	}

	// 4. User CRUD + RBAC check + password change + disable invalidates token
	userName := "ginu" + suffix
	t.Cleanup(func() {
		var u model.User
		if db.Where("username = ?", userName).First(&u).Error == nil {
			_ = jwtManager.InvalidateTokens(ctx, u.ID)
			db.Where("user_id = ?", u.ID).Delete(&model.UserRole{})
			db.Delete(&u)
		}
	})

	status, resp = doJSON(t, engine, "/user/add", adminToken, map[string]any{
		"username": userName,
		"password": encryptPwd("user@1234"),
		"status":   1,
		"roleIds":  []int{testRole.ID},
	})
	if status != http.StatusOK || resp.Code != "000000" {
		t.Fatalf("user add failed: %d %+v", status, resp)
	}
	var testUser model.User
	if err := db.Where("username = ?", userName).First(&testUser).Error; err != nil {
		t.Fatalf("query created user: %v", err)
	}

	// Normal user login: allowed on /role/list/enabled, forbidden (403) on /user/list/page
	userToken := loginAs(userName, "user@1234")
	status, _ = doJSON(t, engine, "/role/list/enabled", userToken, nil)
	if status != http.StatusOK {
		t.Fatalf("expected 200 for bound API /role/list/enabled, got %d", status)
	}
	status, _ = doJSON(t, engine, "/user/list/page", userToken, map[string]any{"current": 1, "size": 10})
	if status != http.StatusForbidden {
		t.Fatalf("expected 403 for unbound API /user/list/page, got %d", status)
	}

	// Self change password invalidates old token
	status, _ = doJSON(t, engine, "/auth/password", userToken, map[string]any{
		"oldPassword": encryptPwd("user@1234"),
		"newPassword": encryptPwd("user@5678"),
	})
	if status != http.StatusOK {
		t.Fatalf("auth/password failed: %d", status)
	}
	status, _ = doJSON(t, engine, "/auth/detail", userToken, nil)
	if status != http.StatusUnauthorized {
		t.Fatalf("expected old token invalidated (401), got %d", status)
	}

	// Admin user list / detail / edit / password / delete
	for _, tc := range []struct {
		path string
		body any
	}{
		{"/user/list/page", map[string]any{"current": 1, "size": 10, "username": userName}},
		{"/user/detail", map[string]any{"id": testUser.ID}},
		{"/user/edit", map[string]any{"id": testUser.ID, "status": 0, "roleIds": []int{testRole.ID}}},
		{"/user/password", map[string]any{"id": testUser.ID, "newPassword": encryptPwd("user@9999"), "confirmPassword": encryptPwd("user@9999")}},
		{"/user/delete", map[string]any{"id": testUser.ID}},
	} {
		st, rp := doJSON(t, engine, tc.path, adminToken, tc.body)
		if st != http.StatusOK || rp.Code != "000000" {
			t.Fatalf("%s failed: status=%d resp=%+v", tc.path, st, rp)
		}
	}

	// 5. Menu CRUD + child-delete protection + tree + buttons
	menuName := "ginmenu" + suffix
	btnName := "ginbtn" + suffix
	t.Cleanup(func() {
		db.Where("name IN ?", []string{menuName, btnName}).Delete(&model.Menu{})
	})

	status, resp = doJSON(t, engine, "/menu/add", adminToken, map[string]any{
		"name": menuName, "sort": 99, "status": 1, "type": 1, "parentId": 0,
	})
	if status != http.StatusOK || resp.Code != "000000" {
		t.Fatalf("menu add failed: %d %+v", status, resp)
	}
	var createdMenu model.Menu
	if err := db.Where("name = ?", menuName).First(&createdMenu).Error; err != nil {
		t.Fatalf("query created menu: %v", err)
	}

	status, resp = doJSON(t, engine, "/menu/add", adminToken, map[string]any{
		"name": btnName, "sort": 1, "status": 1, "type": 2, "parentId": createdMenu.ID,
	})
	if status != http.StatusOK || resp.Code != "000000" {
		t.Fatalf("button add failed: %d %+v", status, resp)
	}
	var createdBtn model.Menu
	if err := db.Where("name = ?", btnName).First(&createdBtn).Error; err != nil {
		t.Fatalf("query created button: %v", err)
	}

	// Parent with child cannot be deleted
	status, _ = doJSON(t, engine, "/menu/delete", adminToken, map[string]any{"id": createdMenu.ID})
	if status != http.StatusBadRequest {
		t.Fatalf("expected 400 deleting menu with child, got %d", status)
	}

	for _, tc := range []struct {
		path string
		body any
	}{
		{"/menu/tree", nil},
		{"/menu/button/tree/enabled", nil},
		{"/menu/button/list", map[string]any{"parentId": createdMenu.ID}},
		{"/menu/detail", map[string]any{"id": createdMenu.ID}},
		{"/menu/edit", map[string]any{"id": createdMenu.ID, "name": menuName, "sort": 100, "status": 1, "type": 1, "parentId": 0}},
		{"/menu/delete", map[string]any{"id": createdBtn.ID}},
		{"/menu/delete", map[string]any{"id": createdMenu.ID}},
	} {
		st, rp := doJSON(t, engine, tc.path, adminToken, tc.body)
		if st != http.StatusOK || rp.Code != "000000" {
			t.Fatalf("%s failed: status=%d resp=%+v", tc.path, st, rp)
		}
	}

	// 6. API CRUD + list/page/enabled
	apiPath := "/gin-test/" + suffix
	t.Cleanup(func() {
		db.Where("path = ?", apiPath).Delete(&model.API{})
	})

	status, resp = doJSON(t, engine, "/api/add", adminToken, map[string]any{
		"name": "测试接口", "group": "测试分组", "method": "post", "path": apiPath, "status": 1,
	})
	if status != http.StatusOK || resp.Code != "000000" {
		t.Fatalf("api add failed: %d %+v", status, resp)
	}
	var createdAPI model.API
	if err := db.Where("path = ?", apiPath).First(&createdAPI).Error; err != nil {
		t.Fatalf("query created api: %v", err)
	}

	for _, tc := range []struct {
		path string
		body any
	}{
		{"/api/list/page", map[string]any{"current": 1, "size": 10, "group": "测试分组", "method": "post", "path": apiPath}},
		{"/api/list/enabled", nil},
		{"/api/detail", map[string]any{"id": createdAPI.ID}},
		{"/api/edit", map[string]any{"id": createdAPI.ID, "name": "测试接口改", "group": "测试分组", "method": "POST", "path": apiPath, "status": 1}},
		{"/api/delete", map[string]any{"id": createdAPI.ID}},
		{"/role/delete", map[string]any{"id": testRole.ID}},
	} {
		st, rp := doJSON(t, engine, tc.path, adminToken, tc.body)
		if st != http.StatusOK || rp.Code != "000000" {
			t.Fatalf("%s failed: status=%d resp=%+v", tc.path, st, rp)
		}
	}
}
