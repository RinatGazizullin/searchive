package identity

import (
	"strings"
	"unicode/utf8"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	MinUsernameLen = 1
	MaxUsernameLen = 20
	MinPasswordLen = 8
	MaxPasswordLen = 72
	MaxNameLen     = 128
)

func ValidateUsername(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length < MinUsernameLen || length > MaxUsernameLen {
		return "", &shared.ValidationError{
			Field:   "username",
			Message: "must be between 1 and 20 characters",
		}
	}
	return trimmed, nil
}

func ValidatePassword(password string) error {
	if len(password) < MinPasswordLen {
		return &shared.ValidationError{
			Field:   "password",
			Message: "must be at least 8 characters",
		}
	}
	if len(password) > MaxPasswordLen {
		return &shared.ValidationError{
			Field:   "password",
			Message: "must not exceed 72 bytes",
		}
	}
	return nil
}

func NormalizeOptionalName(field string, raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > MaxNameLen {
		return nil, &shared.ValidationError{
			Field:   field,
			Message: "must not exceed 128 characters",
		}
	}
	return &trimmed, nil
}
