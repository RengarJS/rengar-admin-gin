package service

import (
	"encoding/json"
	"strings"
	"testing"

	"rengari-admin-gin/internal/constant"
	"rengari-admin-gin/internal/model"
)

func TestNextMenuCode(t *testing.T) {
	if got := NextMenuCode("menu", nil); got != "menu0001" {
		t.Fatalf("expected menu0001, got %s", got)
	}
	if got := NextMenuCode("menu", []string{"menu0001", "menu0007", "menu0003"}); got != "menu0008" {
		t.Fatalf("expected menu0008, got %s", got)
	}
	if got := NextMenuCode("btn", []string{"btn0019", "btn0002"}); got != "btn0020" {
		t.Fatalf("expected btn0020, got %s", got)
	}
}

func TestBuildMenuTree(t *testing.T) {
	menus := []model.Menu{
		{BaseModel: model.BaseModel{ID: 1}, Name: "B", Sort: 2, Status: constant.StatusEnabled, Type: constant.MenuTypeMenu, ParentID: 0, Code: "menu0001"},
		{BaseModel: model.BaseModel{ID: 2}, Name: "A", Sort: 1, Status: constant.StatusEnabled, Type: constant.MenuTypeMenu, ParentID: 0, Code: "menu0002"},
		{BaseModel: model.BaseModel{ID: 3}, Name: "A-1", Sort: 1, Status: constant.StatusEnabled, Type: constant.MenuTypeMenu, ParentID: 2, Code: "menu0003"},
	}

	tree := BuildMenuTree(menus)
	if len(tree) != 2 {
		t.Fatalf("expected 2 roots, got %d", len(tree))
	}
	if tree[0].ID != 2 || len(tree[0].Children) != 1 || tree[0].Children[0].ID != 3 {
		t.Fatalf("unexpected tree ordering/nesting: %+v", tree)
	}

	// 叶子节点序列化时不应包含 children 字段（与 FastAPI exclude_unset=True 对齐）
	b, err := json.Marshal(tree[1])
	if err != nil {
		t.Fatalf("marshal leaf: %v", err)
	}
	if strings.Contains(string(b), `"children"`) {
		t.Fatalf("leaf node should omit empty children field, got %s", string(b))
	}
}
