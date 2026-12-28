package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSON 自定义JSON类型
type JSON map[string]interface{}

// Scan 实现 sql.Scanner，兼容 PostgreSQL jsonb 返回的 []byte/string/null。
func (j *JSON) Scan(value interface{}) error {
	if value == nil {
		*j = JSON{}
		return nil
	}
	var data []byte
	switch v := value.(type) {
	case []byte:
		data = v
	case string:
		data = []byte(v)
	default:
		return fmt.Errorf("model.JSON: unsupported scan type %T", value)
	}
	if len(data) == 0 {
		*j = JSON{}
		return nil
	}
	parsed := JSON{}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return fmt.Errorf("model.JSON: invalid json %q: %w", data, err)
	}
	*j = parsed
	return nil
}

// Value 实现 driver.Valuer，将 map 序列化为 JSON 文本存库。
func (j JSON) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}
