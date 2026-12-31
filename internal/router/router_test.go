package router

import (
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRouteInventoryMatchesFastAPI(t *testing.T) {
	engine, protected := New(gin.TestMode, Dependencies{})

	if len(protected) != 29 {
		t.Fatalf("expected 29 RBAC-protected routes, got %d", len(protected))
	}

	routes := engine.Routes()
	if len(routes) != 36 {
		t.Fatalf("expected 36 total routes, got %d", len(routes))
	}

	expectedPaths := map[string]bool{
		"POST /captcha/generate":         true,
		"POST /captcha/verify":           true,
		"POST /auth/public-key":          true,
		"POST /auth/login":               true,
		"POST /auth/detail":              true,
		"POST /auth/logout":              true,
		"POST /auth/password":            true,
		"POST /user/add":                 true,
		"POST /user/list/page":           true,
		"POST /user/detail":              true,
		"POST /user/edit":                true,
		"POST /user/password":            true,
		"POST /user/delete":              true,
		"POST /role/add":                 true,
		"POST /role/list/page":           true,
		"POST /role/list/enabled":        true,
		"POST /role/config":              true,
		"POST /role/config/detail":       true,
		"POST /role/api/config":          true,
		"POST /role/api/config/detail":   true,
		"POST /role/detail":              true,
		"POST /role/edit":                true,
		"POST /role/delete":              true,
		"POST /menu/add":                 true,
		"POST /menu/tree":                true,
		"POST /menu/edit":                true,
		"POST /menu/detail":              true,
		"POST /menu/delete":              true,
		"POST /menu/button/list":         true,
		"POST /menu/button/tree/enabled": true,
		"POST /api/add":                  true,
		"POST /api/list/page":            true,
		"POST /api/detail":               true,
		"POST /api/edit":                 true,
		"POST /api/delete":               true,
		"POST /api/list/enabled":         true,
	}

	for _, r := range routes {
		key := r.Method + " " + r.Path
		if !expectedPaths[key] {
			t.Errorf("unexpected route registered: %s", key)
		}
		delete(expectedPaths, key)
	}
	for missing := range expectedPaths {
		t.Errorf("missing expected route: %s", missing)
	}
}
