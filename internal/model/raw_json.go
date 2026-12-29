package model

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// RawJSON preserves arbitrary JSON structures without forcing a Go type.
type RawJSON json.RawMessage

// Scan implements sql.Scanner.
func (r *RawJSON) Scan(value interface{}) error {
	if value == nil {
		*r = RawJSON("{}")
		return nil
	}
	switch v := value.(type) {
	case []byte:
		*r = append(RawJSON(nil), v...)
	case string:
		*r = RawJSON(v)
	default:
		return fmt.Errorf("model.RawJSON: unsupported scan type %T", value)
	}
	if len(*r) == 0 {
		*r = RawJSON("{}")
	}
	return nil
}

// Value implements driver.Valuer.
func (r RawJSON) Value() (driver.Value, error) {
	if len(r) == 0 {
		return "{}", nil
	}
	return string(r), nil
}

// MarshalJSON returns the stored JSON bytes unchanged.
func (r RawJSON) MarshalJSON() ([]byte, error) {
	if len(r) == 0 {
		return []byte("{}"), nil
	}
	return r, nil
}
