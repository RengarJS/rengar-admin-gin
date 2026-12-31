package constant

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

const AdminRoleID = 1

// Status 通用启停状态：API 层使用 0/1，数据库存储 MySQL ENUM('disabled','enabled')
type Status int

const (
	StatusDisabled Status = 0
	StatusEnabled  Status = 1
)

func (s Status) IsValid() bool {
	return s == StatusDisabled || s == StatusEnabled
}

func (s Status) String() string {
	switch s {
	case StatusDisabled:
		return "disabled"
	case StatusEnabled:
		return "enabled"
	default:
		return ""
	}
}

func (s Status) Value() (driver.Value, error) {
	switch s {
	case StatusDisabled:
		return "disabled", nil
	case StatusEnabled:
		return "enabled", nil
	default:
		return nil, fmt.Errorf("invalid status value: %d", s)
	}
}

func (s *Status) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan nil into Status")
	}
	var str string
	switch v := value.(type) {
	case []byte:
		str = string(v)
	case string:
		str = v
	case int64:
		*s = Status(v)
		if !s.IsValid() {
			return fmt.Errorf("invalid status int: %d", v)
		}
		return nil
	default:
		return fmt.Errorf("unsupported type %T for Status", value)
	}
	switch str {
	case "disabled", "0":
		*s = StatusDisabled
	case "enabled", "1":
		*s = StatusEnabled
	default:
		return fmt.Errorf("invalid status db value: %q", str)
	}
	return nil
}

func (s Status) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(s))
}

func (s *Status) UnmarshalJSON(data []byte) error {
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("status must be an integer (0 or 1)")
	}
	val := Status(n)
	if !val.IsValid() {
		return fmt.Errorf("invalid status: %d (must be 0 or 1)", n)
	}
	*s = val
	return nil
}

// MenuType 菜单类型：API 层使用 1/2，数据库存储 MySQL ENUM('menu','button')
type MenuType int

const (
	MenuTypeMenu   MenuType = 1
	MenuTypeButton MenuType = 2
)

func (t MenuType) IsValid() bool {
	return t == MenuTypeMenu || t == MenuTypeButton
}

func (t MenuType) String() string {
	switch t {
	case MenuTypeMenu:
		return "menu"
	case MenuTypeButton:
		return "button"
	default:
		return ""
	}
}

func (t MenuType) Value() (driver.Value, error) {
	switch t {
	case MenuTypeMenu:
		return "menu", nil
	case MenuTypeButton:
		return "button", nil
	default:
		return nil, fmt.Errorf("invalid menu type value: %d", t)
	}
}

func (t *MenuType) Scan(value any) error {
	if value == nil {
		return fmt.Errorf("cannot scan nil into MenuType")
	}
	var str string
	switch v := value.(type) {
	case []byte:
		str = string(v)
	case string:
		str = v
	case int64:
		*t = MenuType(v)
		if !t.IsValid() {
			return fmt.Errorf("invalid menu type int: %d", v)
		}
		return nil
	default:
		return fmt.Errorf("unsupported type %T for MenuType", value)
	}
	switch str {
	case "menu", "1":
		*t = MenuTypeMenu
	case "button", "2":
		*t = MenuTypeButton
	default:
		return fmt.Errorf("invalid menu type db value: %q", str)
	}
	return nil
}

func (t MenuType) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(t))
}

func (t *MenuType) UnmarshalJSON(data []byte) error {
	var n int
	if err := json.Unmarshal(data, &n); err != nil {
		return fmt.Errorf("menu type must be an integer (1 or 2)")
	}
	val := MenuType(n)
	if !val.IsValid() {
		return fmt.Errorf("invalid menu type: %d (must be 1 or 2)", n)
	}
	*t = val
	return nil
}
