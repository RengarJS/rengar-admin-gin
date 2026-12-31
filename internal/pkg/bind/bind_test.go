package bind

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"testing"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/dto"

	"github.com/gin-gonic/gin"
)

func TestBindSnakeAndCamelCase(t *testing.T) {
	gin.SetMode(gin.TestMode)

	// 1. snake_case login payload
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(
		http.MethodPost,
		"/auth/login",
		bytes.NewBufferString(`{"username":"admin","password":"admin@2027","captcha_token":"tok123"}`),
	)
	var loginReq dto.AuthLoginRequest
	if err := JSON(c, &loginReq); err != nil {
		t.Fatalf("expected snake_case login payload to bind, got error: %v", err)
	}
	if loginReq.CaptchaToken != "tok123" {
		t.Fatalf("expected captchaToken=tok123, got %q", loginReq.CaptchaToken)
	}

	// 2. zero values (parentId=0, status=0)
	rec2 := httptest.NewRecorder()
	c2, _ := gin.CreateTestContext(rec2)
	c2.Request = httptest.NewRequest(
		http.MethodPost,
		"/menu/add",
		bytes.NewBufferString(`{"name":"根菜单","type":1,"parent_id":0,"status":0}`),
	)
	var menuReq dto.MenuAddRequest
	if err := JSON(c2, &menuReq); err != nil {
		t.Fatalf("expected zero parent_id/status to bind, got error: %v", err)
	}
	if menuReq.ParentID == nil || *menuReq.ParentID != 0 {
		t.Fatalf("expected parentId=0, got %v", menuReq.ParentID)
	}
	if menuReq.Status == nil || *menuReq.Status != constant.StatusDisabled {
		t.Fatalf("expected status=0, got %v", menuReq.Status)
	}

	// 3. UserPasswordRequest binds distinct RSA-OAEP ciphertexts (equality checked post-decrypt) and rejects empty confirmPassword
	rec3 := httptest.NewRecorder()
	c3, _ := gin.CreateTestContext(rec3)
	c3.Request = httptest.NewRequest(
		http.MethodPost,
		"/user/password",
		bytes.NewBufferString(`{"id":1,"new_password":"cipher1","confirm_password":"cipher2"}`),
	)
	var pwdReq dto.UserPasswordRequest
	if err := JSON(c3, &pwdReq); err != nil {
		t.Fatalf("expected distinct ciphertexts to bind, got error: %v", err)
	}
	if pwdReq.NewPassword != "cipher1" || pwdReq.ConfirmPassword != "cipher2" {
		t.Fatalf("unexpected bound password fields: %+v", pwdReq)
	}

	rec4 := httptest.NewRecorder()
	c4, _ := gin.CreateTestContext(rec4)
	c4.Request = httptest.NewRequest(
		http.MethodPost,
		"/user/password",
		bytes.NewBufferString(`{"id":1,"newPassword":"cipher1"}`),
	)
	var pwdMissingReq dto.UserPasswordRequest
	if err := JSON(c4, &pwdMissingReq); err == nil {
		t.Fatalf("expected validation error for missing confirmPassword")
	}
}
