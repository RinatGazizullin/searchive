package moderation_test

import (
	"errors"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestValidateResolutionInvariants(t *testing.T) {
	actions, err := moderation.ValidateResolution(moderation.DecisionDismissed, nil)
	if err != nil || len(actions) != 0 {
		t.Fatalf("expected dismissed with empty actions to succeed, got actions=%v err=%v", actions, err)
	}

	if _, err := moderation.ValidateResolution(moderation.DecisionDismissed, []moderation.Action{moderation.ActionReporterWarned}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for dismissed with actions, got %v", err)
	}

	if _, err := moderation.ValidateResolution(moderation.DecisionActionTaken, nil); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for action_taken without actions, got %v", err)
	}

	if _, err := moderation.ValidateResolution(moderation.DecisionActionTaken, []moderation.Action{
		moderation.ActionAuthorWarned,
		moderation.ActionAuthorBanned,
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for author_warned + author_banned, got %v", err)
	}

	if _, err := moderation.ValidateResolution(moderation.DecisionActionTaken, []moderation.Action{
		moderation.ActionContentRemoved,
		moderation.ActionContentRestored,
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for content_removed + content_restored, got %v", err)
	}

	if _, err := moderation.ValidateResolution(moderation.Decision("invalid"), nil); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for invalid decision, got %v", err)
	}

	if _, err := moderation.ValidateResolution(moderation.DecisionActionTaken, []moderation.Action{moderation.Action("unknown")}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for unknown action, got %v", err)
	}

	deduped, err := moderation.ValidateResolution(moderation.DecisionActionTaken, []moderation.Action{
		moderation.ActionContentRemoved,
		moderation.ActionAuthorBanned,
		moderation.ActionContentRemoved,
	})
	if err != nil {
		t.Fatalf("expected valid actions to succeed, got %v", err)
	}
	if len(deduped) != 2 {
		t.Fatalf("expected 2 deduplicated actions, got %d", len(deduped))
	}
}
