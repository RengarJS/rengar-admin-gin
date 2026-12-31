package bind

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"strings"
	"unicode"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

// JSON 绑定请求体：兼容 camelCase 与 snake_case 字段名（与 FastAPI populate_by_name=True 对齐），并执行 validator 校验
func JSON(c *gin.Context, dst any) error {
	if c.Request == nil || c.Request.Body == nil {
		return errors.New("empty request body")
	}

	raw, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return errors.New("empty request body")
	}

	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var generic any
	if err := dec.Decode(&generic); err != nil {
		return err
	}

	normalized := normalizeKeys(generic)
	normalizedBytes, err := json.Marshal(normalized)
	if err != nil {
		return err
	}

	if err := json.Unmarshal(normalizedBytes, dst); err != nil {
		return err
	}

	if binding.Validator != nil {
		if err := binding.Validator.ValidateStruct(dst); err != nil {
			return err
		}
	}

	return nil
}

func normalizeKeys(v any) any {
	switch val := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(val))
		// 先保留非下划线字段（camelCase 优先）
		for k, item := range val {
			if !strings.Contains(k, "_") {
				out[k] = normalizeKeys(item)
			}
		}
		// 将 snake_case 字段映射为 camelCase（不覆盖已存在的 camelCase 字段）
		for k, item := range val {
			if strings.Contains(k, "_") {
				camel := snakeToCamel(k)
				if _, exists := out[camel]; !exists {
					out[camel] = normalizeKeys(item)
				}
			}
		}
		return out
	case []any:
		for i, item := range val {
			val[i] = normalizeKeys(item)
		}
		return val
	default:
		return v
	}
}

func snakeToCamel(s string) string {
	parts := strings.Split(s, "_")
	var b strings.Builder
	for _, part := range parts {
		if part == "" {
			continue
		}
		if b.Len() == 0 {
			b.WriteString(part)
			continue
		}
		runes := []rune(part)
		runes[0] = unicode.ToUpper(runes[0])
		b.WriteString(string(runes))
	}
	return b.String()
}
