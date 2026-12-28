package model

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/google/uuid"
)

// StringArray 映射 PostgreSQL text[]
type StringArray []string

// UUIDArray 映射 PostgreSQL uuid[]
type UUIDArray []uuid.UUID

func (a StringArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	encoded := make([]string, len(a))
	for i, value := range a {
		encoded[i] = quotePostgresArrayElement(value)
	}
	return "{" + strings.Join(encoded, ",") + "}", nil
}

func (a *StringArray) Scan(value interface{}) error {
	values, err := scanPostgresArray(value)
	if err != nil {
		return err
	}
	result := make(StringArray, len(values))
	for i, item := range values {
		result[i] = item
	}
	*a = result
	return nil
}

func (a UUIDArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	encoded := make([]string, len(a))
	for i, value := range a {
		encoded[i] = quotePostgresArrayElement(value.String())
	}
	return "{" + strings.Join(encoded, ",") + "}", nil
}

func (a *UUIDArray) Scan(value interface{}) error {
	values, err := scanPostgresArray(value)
	if err != nil {
		return err
	}
	result := make(UUIDArray, len(values))
	for i, item := range values {
		parsed, err := uuid.Parse(item)
		if err != nil {
			return fmt.Errorf("invalid uuid array element %q: %w", item, err)
		}
		result[i] = parsed
	}
	*a = result
	return nil
}

func quotePostgresArrayElement(value string) string {
	if value == "" {
		return `""`
	}
	if !strings.ContainsAny(value, `{},"\\ \t\r\n`) {
		return value
	}
	escaped := strings.ReplaceAll(value, `\`, `\\`)
	escaped = strings.ReplaceAll(escaped, `"`, `\"`)
	return `"` + escaped + `"`
}

func scanPostgresArray(value interface{}) ([]string, error) {
	var raw string
	switch typed := value.(type) {
	case nil:
		return nil, nil
	case []byte:
		raw = string(typed)
	case string:
		raw = typed
	case json.RawMessage:
		raw = string(typed)
	default:
		return nil, fmt.Errorf("cannot scan %T into PostgreSQL array", value)
	}

	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "{}" {
		return []string{}, nil
	}
	if !strings.HasPrefix(raw, "{") || !strings.HasSuffix(raw, "}") {
		return nil, fmt.Errorf("invalid PostgreSQL array literal: %s", raw)
	}
	body := raw[1 : len(raw)-1]
	return splitPostgresArrayBody(body)
}

func splitPostgresArrayBody(body string) ([]string, error) {
	var result []string
	var current strings.Builder
	inQuotes := false
	escaped := false
	for _, char := range body {
		if escaped {
			current.WriteRune(char)
			escaped = false
			continue
		}
		if char == '\\' && inQuotes {
			escaped = true
			continue
		}
		if char == '"' {
			inQuotes = !inQuotes
			continue
		}
		if char == ',' && !inQuotes {
			result = append(result, current.String())
			current.Reset()
			continue
		}
		if char == '{' || char == '}' {
			return nil, errors.New("nested PostgreSQL arrays are not supported")
		}
		current.WriteRune(char)
	}
	if inQuotes {
		return nil, errors.New("unterminated PostgreSQL array element")
	}
	if current.Len() > 0 || len(result) > 0 {
		result = append(result, current.String())
	}
	return result, nil
}
