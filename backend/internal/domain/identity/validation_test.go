package identity

import (
	"errors"
	"strings"
	"testing"

	"github.com/ProtosKey/searchive/backend/internal/domain/shared"
)

func TestValidateUsername(t *testing.T) {
	valid20 := strings.Repeat("a", 20)
	if got, err := ValidateUsername("  " + valid20 + "  "); err != nil || got != valid20 {
		t.Fatalf("expected 20-char username to pass, got (%q, %v)", got, err)
	}

	tooLong := strings.Repeat("a", 21)
	if _, err := ValidateUsername(tooLong); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 21-char username, got %v", err)
	}

	if _, err := ValidateUsername("   "); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank username, got %v", err)
	}
}
