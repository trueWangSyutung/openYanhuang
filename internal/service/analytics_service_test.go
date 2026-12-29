package service

import (
	"errors"
	"testing"
)

func TestSanitizeAnalyticsSQLAcceptsAllowedSelect(t *testing.T) {
	result, err := sanitizeAnalyticsSQL("SELECT manufacturer, COUNT(*) AS devices FROM devices GROUP BY manufacturer", 10, 100)
	if err != nil {
		t.Fatalf("expected valid SQL, got %v", err)
	}
	if result.limit != 10 {
		t.Fatalf("unexpected limit: %d", result.limit)
	}
	if !contains(result.sql, "FROM devices") || !contains(result.sql, "LIMIT 10") {
		t.Fatalf("unexpected wrapped SQL: %s", result.sql)
	}
}

func TestSanitizeAnalyticsSQLRejectsMutation(t *testing.T) {
	_, err := sanitizeAnalyticsSQL("DELETE FROM devices", 10, 100)
	if !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected invalid SQL error, got %v", err)
	}
}

func TestSanitizeAnalyticsSQLRejectsUnknownTable(t *testing.T) {
	_, err := sanitizeAnalyticsSQL("SELECT * FROM users", 10, 100)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("expected forbidden table error, got %v", err)
	}
}

func TestSanitizeAnalyticsSQLRejectsMultipleStatements(t *testing.T) {
	_, err := sanitizeAnalyticsSQL("SELECT 1; SELECT 2", 10, 100)
	if !errors.Is(err, ErrInvalidParam) {
		t.Fatalf("expected single statement error, got %v", err)
	}
}

func contains(value, needle string) bool {
	return len(value) >= len(needle) && (value == needle || (len(needle) > 0 && indexOf(value, needle) >= 0))
}

func indexOf(value, needle string) int {
	for i := 0; i+len(needle) <= len(value); i++ {
		if value[i:i+len(needle)] == needle {
			return i
		}
	}
	return -1
}
