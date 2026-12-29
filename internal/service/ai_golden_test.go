package service

import (
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/ai"
	"github.com/yanhuang/yanhuang/internal/config"
)

func TestGoldenSetHasEnoughCasesAndPassesSanitizer(t *testing.T) {
	cases, err := ai.GoldenCases()
	if err != nil {
		t.Fatalf("load golden cases: %v", err)
	}
	if len(cases) < 20 {
		t.Fatalf("expected at least 20 golden cases, got %d", len(cases))
	}
	projectID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	for _, item := range cases {
		sqlText := strings.ReplaceAll(item.SQL, "{project_id}", "'"+projectID.String()+"'")
		if _, err := sanitizeAnalyticsSQL(sqlText, 1000, 1000); err != nil {
			t.Fatalf("case %s failed sanitizer: %v\n%s", item.ID, err, sqlText)
		}
		lower := strings.ToLower(sqlText)
		for _, table := range item.Tables {
			if !strings.Contains(lower, strings.ToLower(table)) {
				t.Fatalf("case %s expected table %s in SQL", item.ID, table)
			}
		}
	}
}

func TestValidateNL2SQLSafetyRequiresProjectAndTimeScope(t *testing.T) {
	projectID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	valid := "SELECT event_name, COUNT(*) AS c FROM device_events WHERE project_id = '" + projectID.String() + "' AND event_time >= now() - interval '7 days' GROUP BY event_name LIMIT 100"
	if reason := validateNL2SQLSafety(valid, projectID); reason != "" {
		t.Fatalf("expected valid SQL, got %s", reason)
	}
	if reason := validateNL2SQLSafety(strings.ReplaceAll(valid, projectID.String(), "22222222-2222-4222-8222-222222222222"), projectID); reason == "" {
		t.Fatal("expected missing project filter to be rejected")
	}
	noTime := "SELECT COUNT(*) AS c FROM device_events WHERE project_id = '" + projectID.String() + "' LIMIT 10"
	if reason := validateNL2SQLSafety(noTime, projectID); reason == "" {
		t.Fatal("expected missing time range to be rejected")
	}
	if reason := validateNL2SQLSafety("DELETE FROM devices WHERE project_id = '"+projectID.String()+"'", projectID); reason == "" {
		t.Fatal("expected DML to be rejected")
	}
}

func TestParseNL2SQLProposalHandlesClarify(t *testing.T) {
	proposal, err := parseNL2SQLProposal(`{"clarify":"缺少时间范围"}`)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if proposal.Clarify != "缺少时间范围" {
		t.Fatalf("unexpected clarify: %s", proposal.Clarify)
	}
}

func TestValidateGeneratedSQLRequiresPlaceholderAndLimit(t *testing.T) {
	svc := &aiService{cfg: &config.Config{Analytics: config.AnalyticsConfig{MaxRows: 1000}}}
	projectID := uuid.New()
	valid := "SELECT device_id, COUNT(*) AS c FROM device_events WHERE project_id = {project_id} AND event_time >= now() - interval '7 days' GROUP BY device_id LIMIT 100"
	if reason := svc.validateGeneratedSQL(valid, projectID, ""); reason != "" {
		t.Fatalf("expected valid generated SQL, got %s", reason)
	}
	if reason := svc.validateGeneratedSQL("SELECT COUNT(*) AS c FROM devices", projectID, ""); reason == "" {
		t.Fatal("expected missing placeholder rejection")
	}
	if reason := svc.validateGeneratedSQL("SELECT COUNT(*) AS c FROM devices WHERE project_id = {project_id}", projectID, ""); reason == "" {
		t.Fatal("expected missing limit rejection")
	}
}
