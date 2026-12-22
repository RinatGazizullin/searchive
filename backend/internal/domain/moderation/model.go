package moderation

import (
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const MaxResolutionTextLength = 2000

type Reason string

const (
	ReasonSpam          Reason = "spam"
	ReasonHarassment    Reason = "harassment"
	ReasonInappropriate Reason = "inappropriate"
	ReasonIllegal       Reason = "illegal"
	ReasonViolence      Reason = "violence"
	ReasonOther         Reason = "other"
)

func (r Reason) Valid() bool {
	switch r {
	case ReasonSpam,
		ReasonHarassment,
		ReasonInappropriate,
		ReasonIllegal,
		ReasonViolence,
		ReasonOther:
		return true
	default:
		return false
	}
}

type Status string

const (
	StatusPending   Status = "pending"
	StatusReviewing Status = "reviewing"
	StatusClosed    Status = "closed"
)

func (s Status) Valid() bool {
	switch s {
	case StatusPending, StatusReviewing, StatusClosed:
		return true
	default:
		return false
	}
}

type Decision string

const (
	DecisionDismissed   Decision = "dismissed"
	DecisionActionTaken Decision = "action_taken"
)

func (d Decision) Valid() bool {
	switch d {
	case DecisionDismissed, DecisionActionTaken:
		return true
	default:
		return false
	}
}

type Action string

const (
	ActionContentRemoved  Action = "content_removed"
	ActionContentRestored Action = "content_restored"
	ActionAuthorWarned    Action = "author_warned"
	ActionAuthorBanned    Action = "author_banned"
	ActionReporterWarned  Action = "reporter_warned"
)

func (a Action) Valid() bool {
	switch a {
	case ActionContentRemoved,
		ActionContentRestored,
		ActionAuthorWarned,
		ActionAuthorBanned,
		ActionReporterWarned:
		return true
	default:
		return false
	}
}

type Report struct {
	ID                int64
	ProjectID         *int64
	ProjectName       *string
	FileID            *int64
	FileName          *string
	SnapshotID        *int64
	ReporterID        *int64
	ReporterUsername  *string
	Reason            Reason
	Status            Status
	ModeratorID       *int64
	ModeratorUsername *string
	Decision          *Decision
	ResolutionActions []Action
	Resolution        *string
	CreatedAt         time.Time
	ResolvedAt        *time.Time
}

type ProjectTarget struct {
	ID       int64
	OwnerID  int64
	IsPublic bool
}

type FileTarget struct {
	ID        int64
	ProjectID int64
	Trashed   bool
}

type SnapshotTarget struct {
	ID        int64
	FileID    int64
	ProjectID int64
}

func ValidateResolution(decision Decision, actions []Action) ([]Action, error) {
	if !decision.Valid() {
		return nil, &shared.ValidationError{Field: "decision", Message: "invalid report decision"}
	}

	seen := make(map[Action]struct{}, len(actions))
	normalized := make([]Action, 0, len(actions))
	for _, action := range actions {
		if !action.Valid() {
			return nil, &shared.ValidationError{Field: "resolution_actions", Message: "invalid moderation action"}
		}
		if _, exists := seen[action]; !exists {
			seen[action] = struct{}{}
			normalized = append(normalized, action)
		}
	}

	if decision == DecisionDismissed && len(normalized) > 0 {
		return nil, &shared.ValidationError{Field: "resolution_actions", Message: "dismissed report cannot have resolution actions"}
	}
	if decision == DecisionActionTaken && len(normalized) == 0 {
		return nil, &shared.ValidationError{Field: "resolution_actions", Message: "action_taken decision requires at least one resolution action"}
	}

	_, hasWarn := seen[ActionAuthorWarned]
	_, hasBan := seen[ActionAuthorBanned]
	if hasWarn && hasBan {
		return nil, &shared.ValidationError{Field: "resolution_actions", Message: "author_warned and author_banned cannot be combined"}
	}

	_, hasRemoved := seen[ActionContentRemoved]
	_, hasRestored := seen[ActionContentRestored]
	if hasRemoved && hasRestored {
		return nil, &shared.ValidationError{Field: "resolution_actions", Message: "content_removed and content_restored cannot be combined"}
	}

	return normalized, nil
}
