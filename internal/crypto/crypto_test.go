package crypto

import (
	"strings"
	"testing"
)

func TestSealAndOpen(t *testing.T) {
	key := strings.Repeat("k", 32)
	secret := "sensitive-value"
	sealed, err := Seal(secret, key)
	if err != nil {
		t.Fatalf("Seal failed: %v", err)
	}
	if sealed == secret {
		t.Fatal("expected encrypted value")
	}
	opened, err := Open(sealed, key)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	if opened != secret {
		t.Fatalf("unexpected opened value: %s", opened)
	}
}

func TestOpenLegacyPlaintext(t *testing.T) {
	opened, err := Open("legacy-value", strings.Repeat("k", 32))
	if err != nil {
		t.Fatalf("legacy Open failed: %v", err)
	}
	if opened != "legacy-value" {
		t.Fatalf("expected legacy value unchanged, got %s", opened)
	}
}
