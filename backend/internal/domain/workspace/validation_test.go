package workspace

import (
	"errors"
	"strings"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestValidateProjectName(t *testing.T) {
	if _, err := ValidateProjectName(""); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty name, got %v", err)
	}
	if _, err := ValidateProjectName("   "); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for whitespace name, got %v", err)
	}

	got, err := ValidateProjectName("  Searchive Docs  ")
	if err != nil || got != "Searchive Docs" {
		t.Fatalf("expected trimmed project name, got (%q, %v)", got, err)
	}

	exact128 := strings.Repeat("п", 128)
	if got, err := ValidateProjectName(exact128); err != nil || got != exact128 {
		t.Fatalf("expected 128-rune project name to pass, got err=%v", err)
	}

	tooLong := strings.Repeat("п", 129)
	if _, err := ValidateProjectName(tooLong); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 129-rune project name, got %v", err)
	}
}

func TestNormalizeProjectDescription(t *testing.T) {
	if got, err := NormalizeProjectDescription(nil); err != nil || got != nil {
		t.Fatalf("expected nil for nil description, got (%v, %v)", got, err)
	}

	blank := "   \n\t "
	if got, err := NormalizeProjectDescription(&blank); err != nil || got != nil {
		t.Fatalf("expected nil for blank description, got (%v, %v)", got, err)
	}

	raw := "  Project overview  "
	if got, err := NormalizeProjectDescription(&raw); err != nil || got == nil || *got != "Project overview" {
		t.Fatalf("expected trimmed description, got (%v, %v)", got, err)
	}

	exact2000 := strings.Repeat("д", 2000)
	if got, err := NormalizeProjectDescription(&exact2000); err != nil || got == nil || *got != exact2000 {
		t.Fatalf("expected 2000-rune description to pass, got err=%v", err)
	}

	tooLong := strings.Repeat("д", 2001)
	if _, err := NormalizeProjectDescription(&tooLong); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 2001-rune description, got %v", err)
	}
}

func TestProjectTypeValid(t *testing.T) {
	for _, valid := range []ProjectType{ProjectTypePrivate, ProjectTypePublic} {
		if !valid.Valid() {
			t.Fatalf("expected project type %q to be valid", valid)
		}
	}
	for _, invalid := range []ProjectType{"", "internal", "PUBLIC"} {
		if invalid.Valid() {
			t.Fatalf("expected project type %q to be invalid", invalid)
		}
	}
}
