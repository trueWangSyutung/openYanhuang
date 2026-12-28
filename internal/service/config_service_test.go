package service

import (
	"testing"

	"github.com/google/uuid"
	"github.com/yanhuang/yanhuang/internal/model"
)

func TestParseValueType(t *testing.T) {
	tests := []struct {
		name      string
		valueType string
		value     string
		want      interface{}
	}{
		{"number int", "number", "42", float64(42)},
		{"number float", "number", "3.14", 3.14},
		{"number invalid", "number", "abc", float64(0)},
		{"boolean true", "boolean", "true", true},
		{"boolean false", "boolean", "false", false},
		{"boolean invalid", "boolean", "yes-please", false},
		{"string", "string", "hello", "hello"},
		{"unknown type", "unknown", "raw", "raw"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ParseValueType(tt.valueType, tt.value); got != tt.want {
				t.Fatalf("ParseValueType(%q, %q) = %#v, want %#v", tt.valueType, tt.value, got, tt.want)
			}
		})
	}
}

func TestCompareVersions(t *testing.T) {
	tests := []struct {
		a, b string
		want int
	}{
		{"1.2.3", "1.2.3", 0},
		{"1.2.4", "1.2.3", 1},
		{"1.2", "1.2.0", 0},
		{"1.10", "1.9", 1},
		{"2", "10", -1},
	}
	for _, tt := range tests {
		if got := compareVersions(tt.a, tt.b); got != tt.want {
			t.Errorf("compareVersions(%q, %q) = %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestMatchCondition(t *testing.T) {
	s := &configService{}
	device := &DeviceInfo{
		Brand:      "Xiaomi",
		Model:      "Redmi K80",
		OS:         "Android",
		OSVersion:  "14.2.1",
		AppVersion: "3.2.0",
	}

	tests := []struct {
		name      string
		condition model.StrategyCondition
		want      bool
	}{
		{"in matched", model.StrategyCondition{Dimension: "brand", Operator: "in", Values: []string{"Redmi", "Xiaomi"}}, true},
		{"in unmatched", model.StrategyCondition{Dimension: "brand", Operator: "in", Values: []string{"Apple"}}, false},
		{"not_in matched", model.StrategyCondition{Dimension: "os", Operator: "not_in", Values: []string{"iOS"}}, true},
		{"not_in unmatched", model.StrategyCondition{Dimension: "os", Operator: "not_in", Values: []string{"Android"}}, false},
		{"eq matched", model.StrategyCondition{Dimension: "model", Operator: "eq", Values: []string{"Redmi K80"}}, true},
		{"eq empty values", model.StrategyCondition{Dimension: "model", Operator: "eq"}, false},
		{"gte true", model.StrategyCondition{Dimension: "os_version", Operator: "gte", Values: []string{"14.0"}}, true},
		{"gte false", model.StrategyCondition{Dimension: "os_version", Operator: "gte", Values: []string{"15.0"}}, false},
		{"lte true", model.StrategyCondition{Dimension: "app_version", Operator: "lte", Values: []string{"3.2"}}, true},
		{"gt true", model.StrategyCondition{Dimension: "app_version", Operator: "gt", Values: []string{"3.1.9"}}, true},
		{"lt false", model.StrategyCondition{Dimension: "app_version", Operator: "lt", Values: []string{"3.2.0"}}, false},
		{"unknown dimension", model.StrategyCondition{Dimension: "unknown", Operator: "in", Values: []string{"x"}}, false},
		{"unknown operator", model.StrategyCondition{Dimension: "brand", Operator: "contains", Values: []string{"Xiaomi"}}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := s.matchCondition(tt.condition, device); got != tt.want {
				t.Fatalf("matchCondition() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestMatchConditionsAllMustPass(t *testing.T) {
	s := &configService{}
	device := &DeviceInfo{Brand: "Xiaomi", OS: "Android"}
	conditions := []model.StrategyCondition{
		{Dimension: "brand", Operator: "eq", Values: []string{"Xiaomi"}},
		{Dimension: "os", Operator: "eq", Values: []string{"Android"}},
	}
	if !s.matchConditions(conditions, device) {
		t.Fatal("expected all matching conditions to pass")
	}
	conditions[1].Values = []string{"iOS"}
	if s.matchConditions(conditions, device) {
		t.Fatal("expected one failing condition to fail the set")
	}
}

func TestIsInRolloutBoundsAndDeterminism(t *testing.T) {
	s := &configService{}
	if s.isInRollout(0, "salt", "device-1") {
		t.Fatal("0% rollout must never include a device")
	}
	if !s.isInRollout(100, "salt", "device-1") {
		t.Fatal("100% rollout must include every device")
	}
	first := s.isInRollout(50, "salt", "device-1")
	second := s.isInRollout(50, "salt", "device-1")
	if first != second {
		t.Fatal("rollout decision must be deterministic for same salt and device")
	}

	included := 0
	const total = 5000
	for i := 0; i < total; i++ {
		if s.isInRollout(50, "salt", "device-"+string(rune('a'+i%26))+"-"+uuid.NewString()) {
			included++
		}
	}
	if included == 0 || included == total {
		t.Fatalf("expected a mix of included/excluded devices, got %d/%d", included, total)
	}
}

func TestCalculateVariant(t *testing.T) {
	s := &configService{}
	v1, v2 := uuid.New(), uuid.New()
	variants := []model.Variant{
		{BaseModel: model.BaseModel{ID: v1}, Name: "control", TrafficWeight: 0},
		{BaseModel: model.BaseModel{ID: v2}, Name: "treatment", TrafficWeight: 100},
	}
	for i := 0; i < 20; i++ {
		if got := s.calculateVariant("salt", "device-"+uuid.NewString(), variants); got != v2.String() {
			t.Fatalf("calculateVariant() = %q, want %q", got, v2.String())
		}
	}

	if got := s.calculateVariant("salt", "device", []model.Variant{
		{BaseModel: model.BaseModel{ID: v1}, TrafficWeight: 40},
	}); got != "" {
		t.Fatalf("incomplete weight sum should return empty variant, got %q", got)
	}
}

func TestSetConfigValue(t *testing.T) {
	configs := map[string]ConfigValue{
		"max_retry": {Type: "number", Value: float64(3)},
	}
	setConfigValue(configs, "max_retry", "42")
	if got, ok := configs["max_retry"].Value.(float64); !ok || got != 42 {
		t.Fatalf("expected number override 42, got %#v", configs["max_retry"].Value)
	}

	setConfigValue(configs, "enable_cache", true)
	if configs["enable_cache"].Type != "boolean" || configs["enable_cache"].Value != true {
		t.Fatalf("unexpected inferred boolean value: %#v", configs["enable_cache"])
	}

	setConfigValue(configs, "title", "hello")
	if configs["title"].Type != "string" || configs["title"].Value != "hello" {
		t.Fatalf("unexpected inferred string value: %#v", configs["title"])
	}
}
