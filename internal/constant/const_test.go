package constant

import (
	"encoding/json"
	"testing"
)

func TestStatusJSONAndSQL(t *testing.T) {
	b, err := json.Marshal(StatusEnabled)
	if err != nil || string(b) != "1" {
		t.Fatalf("expected 1, got %s (err=%v)", string(b), err)
	}

	var s Status
	if err := json.Unmarshal([]byte("0"), &s); err != nil || s != StatusDisabled {
		t.Fatalf("expected StatusDisabled, got %v (err=%v)", s, err)
	}
	if err := json.Unmarshal([]byte("2"), &s); err == nil {
		t.Fatalf("expected error for invalid status 2")
	}

	v, err := StatusEnabled.Value()
	if err != nil || v != "enabled" {
		t.Fatalf("expected 'enabled', got %v (err=%v)", v, err)
	}
	if err := s.Scan([]byte("disabled")); err != nil || s != StatusDisabled {
		t.Fatalf("expected StatusDisabled from scan, got %v (err=%v)", s, err)
	}
}

func TestMenuTypeJSONAndSQL(t *testing.T) {
	b, err := json.Marshal(MenuTypeButton)
	if err != nil || string(b) != "2" {
		t.Fatalf("expected 2, got %s (err=%v)", string(b), err)
	}

	var mt MenuType
	if err := json.Unmarshal([]byte("1"), &mt); err != nil || mt != MenuTypeMenu {
		t.Fatalf("expected MenuTypeMenu, got %v (err=%v)", mt, err)
	}
	if err := json.Unmarshal([]byte("0"), &mt); err == nil {
		t.Fatalf("expected error for invalid menu type 0")
	}

	v, err := MenuTypeMenu.Value()
	if err != nil || v != "menu" {
		t.Fatalf("expected 'menu', got %v (err=%v)", v, err)
	}
	if err := mt.Scan("button"); err != nil || mt != MenuTypeButton {
		t.Fatalf("expected MenuTypeButton from scan, got %v (err=%v)", mt, err)
	}
}
