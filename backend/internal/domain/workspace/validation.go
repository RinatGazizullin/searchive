package workspace

import (
	"strings"
	"unicode/utf8"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	MaxProjectNameLen        = 128
	MaxProjectDescriptionLen = 2000
)

func ValidateProjectName(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	length := utf8.RuneCountInString(trimmed)
	if length == 0 || length > MaxProjectNameLen {
		return "", &shared.ValidationError{
			Field:   "name",
			Message: "must be between 1 and 128 characters",
		}
	}
	return trimmed, nil
}

func NormalizeProjectDescription(raw *string) (*string, error) {
	if raw == nil {
		return nil, nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil, nil
	}
	if utf8.RuneCountInString(trimmed) > MaxProjectDescriptionLen {
		return nil, &shared.ValidationError{
			Field:   "description",
			Message: "must not exceed 2000 characters",
		}
	}
	return &trimmed, nil
}
