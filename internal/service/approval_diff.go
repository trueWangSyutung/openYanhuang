package service

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

// ApprovalFieldDiff is one user-visible field in an approval change.
type ApprovalFieldDiff struct {
	Field  string `json:"field"`
	Before string `json:"before,omitempty"`
	After  string `json:"after,omitempty"`
	Kind   string `json:"kind"`
}

func (s *approvalService) FieldDiff(ticketID uuid.UUID) ([]ApprovalFieldDiff, error) {
	ticket, err := s.GetTicketByID(ticketID)
	if err != nil {
		return nil, err
	}
	if len(ticket.ChangeDiff) == 0 {
		return []ApprovalFieldDiff{}, nil
	}
	fields := map[string]map[string]interface{}{}
	if raw, ok := ticket.ChangeDiff["fields"]; ok {
		if decoded, ok := decodeAnyMap(raw); ok {
			for key, value := range decoded {
				if entry, ok := value.(map[string]interface{}); ok {
					fields[key] = entry
				}
			}
		}
	}
	if len(fields) == 0 {
		if before, ok := decodeAnyMap(ticket.ChangeDiff["before"]); ok {
			after, hasAfter := decodeAnyMap(ticket.ChangeDiff["after"])
			if !hasAfter {
				after = map[string]interface{}{}
			}
			keys := map[string]bool{}
			for key := range before {
				keys[key] = true
			}
			for key := range after {
				keys[key] = true
			}
			for key := range keys {
				fields[key] = map[string]interface{}{"before": before[key], "after": after[key]}
			}
		}
	}
	for key, value := range ticket.ChangeDiff {
		if key == "fields" || key == "before" || key == "after" || strings.HasPrefix(key, "approval_") ||
			key == "notification_channels" || key == "current_approval_step" || key == "source_environment" ||
			key == "target_environment" || key == "sync" || key == "sync_record_id" {
			continue
		}
		if _, exists := fields[key]; !exists {
			fields[key] = map[string]interface{}{"after": value}
		}
	}
	result := make([]ApprovalFieldDiff, 0, len(fields))
	for field, entry := range fields {
		before := entry["before"]
		after := entry["after"]
		kind := "changed"
		if before == nil || before == "" {
			kind = "added"
		}
		if after == nil || after == "" {
			kind = "removed"
		}
		if fmt.Sprint(before) == fmt.Sprint(after) {
			continue
		}
		result = append(result, ApprovalFieldDiff{
			Field:  field,
			Before: stringifyAuditValue(before),
			After:  stringifyAuditValue(after),
			Kind:   kind,
		})
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Field < result[j].Field })
	return result, nil
}

func decodeAnyMap(value interface{}) (map[string]interface{}, bool) {
	switch typed := value.(type) {
	case map[string]interface{}:
		return typed, true
	case model.JSON:
		return typed, true
	case map[string]string:
		result := make(map[string]interface{}, len(typed))
		for key, item := range typed {
			result[key] = item
		}
		return result, true
	case string:
		decoded := map[string]interface{}{}
		if err := json.Unmarshal([]byte(typed), &decoded); err == nil {
			return decoded, true
		}
	case []byte:
		decoded := map[string]interface{}{}
		if err := json.Unmarshal(typed, &decoded); err == nil {
			return decoded, true
		}
	}
	return nil, false
}

func stringifyAuditValue(value interface{}) string {
	if value == nil {
		return ""
	}
	if text, ok := value.(string); ok {
		return text
	}
	encoded, err := json.Marshal(value)
	if err != nil {
		return fmt.Sprint(value)
	}
	return string(encoded)
}
