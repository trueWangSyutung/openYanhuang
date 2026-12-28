package service

import (
	"errors"
	"strings"
	"testing"

	"github.com/yanhuang/yanhuang/internal/model"
	"golang.org/x/crypto/bcrypt"
)

func TestValidatePasswordStrength(t *testing.T) {
	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{"valid", "Secure123", false},
		{"valid mixed", "abc12345", false},
		{"too short", "Ab1", true},
		{"letters only", "abcdefgh", true},
		{"digits only", "12345678", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validatePasswordStrength(tt.password)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validatePasswordStrength(%q) error = %v, wantErr %v", tt.password, err, tt.wantErr)
			}
			if err != nil && !errors.Is(err, ErrInvalidParam) {
				t.Fatalf("expected ErrInvalidParam, got %v", err)
			}
		})
	}
}

func TestHashPassword(t *testing.T) {
	hash, err := hashPassword("Secure123")
	if err != nil {
		t.Fatalf("hashPassword() error = %v", err)
	}
	if hash == "Secure123" {
		t.Fatal("password hash must not equal plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("Secure123")); err != nil {
		t.Fatalf("hash does not verify: %v", err)
	}
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte("Wrong123")); err == nil {
		t.Fatal("wrong password should not verify")
	}
}

func TestValidateExperimentVariants(t *testing.T) {
	tests := []struct {
		name     string
		variants []model.Variant
		wantErr  bool
	}{
		{
			name: "valid",
			variants: []model.Variant{
				{Name: "control", TrafficWeight: 50},
				{Name: "treatment", TrafficWeight: 50},
			},
		},
		{
			name:     "less than two",
			variants: []model.Variant{{Name: "only", TrafficWeight: 100}},
			wantErr:  true,
		},
		{
			name: "empty name",
			variants: []model.Variant{
				{Name: "", TrafficWeight: 50},
				{Name: "treatment", TrafficWeight: 50},
			},
			wantErr: true,
		},
		{
			name: "negative weight",
			variants: []model.Variant{
				{Name: "control", TrafficWeight: 110},
				{Name: "treatment", TrafficWeight: -10},
			},
			wantErr: true,
		},
		{
			name: "weights do not sum to 100",
			variants: []model.Variant{
				{Name: "control", TrafficWeight: 30},
				{Name: "treatment", TrafficWeight: 30},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateExperimentVariants(tt.variants)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateExperimentVariants() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestValidateExperimentVariantsInitializesNilConfigValues(t *testing.T) {
	variants := []model.Variant{
		{Name: "control", TrafficWeight: 50},
		{Name: "treatment", TrafficWeight: 50},
	}
	if err := validateExperimentVariants(variants); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for i, v := range variants {
		if v.ConfigValues == nil {
			t.Fatalf("variant %d ConfigValues was not initialized", i)
		}
	}
}

func TestValidateRollout(t *testing.T) {
	for _, percentage := range []int{0, 50, 100} {
		if err := validateRollout(percentage); err != nil {
			t.Errorf("validateRollout(%d) unexpected error: %v", percentage, err)
		}
	}
	for _, percentage := range []int{-1, 101} {
		if err := validateRollout(percentage); err == nil {
			t.Errorf("validateRollout(%d) expected error", percentage)
		}
	}
}

func TestValidateConfigValue(t *testing.T) {
	tests := []struct {
		name        string
		valueType   string
		value       string
		constraints map[string]interface{}
		wantErr     bool
	}{
		{"number ok", "number", "10", nil, false},
		{"number invalid", "number", "abc", nil, true},
		{"number min violated", "number", "1", map[string]interface{}{"min": 0.0, "max": 10.0}, false},
		{"number below min", "number", "-1", map[string]interface{}{"min": 0.0}, true},
		{"number above max", "number", "11", map[string]interface{}{"max": 10.0}, true},
		{"boolean ok", "boolean", "true", nil, false},
		{"boolean invalid", "boolean", "maybe", nil, true},
		{"string ok", "string", "hello", nil, false},
		{"string too short", "string", "hi", map[string]interface{}{"min_length": 3.0}, true},
		{"string too long", "string", "hello", map[string]interface{}{"max_length": 3.0}, true},
		{"string pattern ok", "string", "abc_123", map[string]interface{}{"pattern": `^[a-z_0-9]+$`}, false},
		{"string pattern violated", "string", "ABC", map[string]interface{}{"pattern": `^[a-z]+$`}, true},
		{"string invalid pattern", "string", "abc", map[string]interface{}{"pattern": "["}, true},
		{"string enum ok", "string", "prod", map[string]interface{}{"enum": []interface{}{"dev", "prod"}}, false},
		{"string enum violated", "string", "staging", map[string]interface{}{"enum": []interface{}{"dev", "prod"}}, true},
		{"unsupported type", "object", "{}", nil, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateConfigValue(tt.valueType, tt.value, tt.constraints)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateConfigValue(%q, %q) error = %v, wantErr %v", tt.valueType, tt.value, err, tt.wantErr)
			}
		})
	}
}

func TestGenerateRandomKey(t *testing.T) {
	keyA := generateRandomKey(32)
	keyB := generateRandomKey(32)
	if len(keyA) != 32 || len(keyB) != 32 {
		t.Fatalf("expected 32 hex characters, got %d and %d", len(keyA), len(keyB))
	}
	if keyA == keyB {
		t.Fatal("two generated keys should not be equal")
	}
	if strings.Trim(keyA, "0123456789abcdef") != "" {
		t.Fatalf("generated key is not lowercase hex: %q", keyA)
	}
	longKey := generateRandomKey(64)
	if len(longKey) != 64 {
		t.Fatalf("expected 64 hex characters, got %d", len(longKey))
	}
}
