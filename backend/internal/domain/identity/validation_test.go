package identity

import (
	"errors"
	"strings"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestValidateUsername(t *testing.T) {
	valid20 := strings.Repeat("a", 20)
	if got, err := ValidateUsername("  " + valid20 + "  "); err != nil || got != valid20 {
		t.Fatalf("expected 20-char username to pass, got (%q, %v)", got, err)
	}

	validCyrillic20 := strings.Repeat("я", 20)
	if got, err := ValidateUsername(validCyrillic20); err != nil || got != validCyrillic20 {
		t.Fatalf("expected 20-rune Cyrillic username to pass, got (%q, %v)", got, err)
	}

	tooLong := strings.Repeat("a", 21)
	if _, err := ValidateUsername(tooLong); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 21-char username, got %v", err)
	}

	tooLongCyrillic := strings.Repeat("я", 21)
	if _, err := ValidateUsername(tooLongCyrillic); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 21-rune Cyrillic username, got %v", err)
	}

	if _, err := ValidateUsername("   "); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank username, got %v", err)
	}
}

func TestValidatePassword(t *testing.T) {
	if err := ValidatePassword("1234567"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 7-char password, got %v", err)
	}
	if err := ValidatePassword("12345678"); err != nil {
		t.Fatalf("expected 8-char password to pass, got %v", err)
	}
	if err := ValidatePassword(strings.Repeat("x", 72)); err != nil {
		t.Fatalf("expected 72-byte password to pass, got %v", err)
	}
	if err := ValidatePassword(strings.Repeat("x", 73)); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 73-byte password, got %v", err)
	}
	if err := ValidatePassword(strings.Repeat("ж", 37)); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for >72-byte UTF-8 password, got %v", err)
	}
}

func TestNormalizeOptionalName(t *testing.T) {
	if got, err := NormalizeOptionalName("first_name", nil); err != nil || got != nil {
		t.Fatalf("expected nil for nil input, got (%v, %v)", got, err)
	}

	blank := "   \t\n  "
	if got, err := NormalizeOptionalName("first_name", &blank); err != nil || got != nil {
		t.Fatalf("expected nil for blank input, got (%v, %v)", got, err)
	}

	padded := "  Rinat  "
	if got, err := NormalizeOptionalName("first_name", &padded); err != nil || got == nil || *got != "Rinat" {
		t.Fatalf("expected trimmed name 'Rinat', got (%v, %v)", got, err)
	}

	exact128 := strings.Repeat("б", 128)
	if got, err := NormalizeOptionalName("second_name", &exact128); err != nil || got == nil || *got != exact128 {
		t.Fatalf("expected 128-rune name to pass, got err=%v", err)
	}

	tooLong := strings.Repeat("б", 129)
	if _, err := NormalizeOptionalName("second_name", &tooLong); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 129-rune name, got %v", err)
	}
}

func TestThemeValid(t *testing.T) {
	for _, valid := range []Theme{ThemeSystem, ThemeLight, ThemeDark} {
		if !valid.Valid() {
			t.Fatalf("expected theme %q to be valid", valid)
		}
	}
	for _, invalid := range []Theme{"", "auto", "DARK", "oled"} {
		if invalid.Valid() {
			t.Fatalf("expected theme %q to be invalid", invalid)
		}
	}
}

func TestPaletteValid(t *testing.T) {
	for _, valid := range []Palette{
		PaletteSapphire, PaletteIndigo, PaletteAmethyst,
		PaletteTeal, PaletteEmerald, PaletteTerracotta, PaletteGraphite,
	} {
		if !valid.Valid() {
			t.Fatalf("expected palette %q to be valid", valid)
		}
	}
	for _, invalid := range []Palette{"", "blue", "SAPPHIRE", "neon"} {
		if invalid.Valid() {
			t.Fatalf("expected palette %q to be invalid", invalid)
		}
	}
}
