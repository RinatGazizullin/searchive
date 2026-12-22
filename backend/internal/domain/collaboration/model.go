package collaboration

import (
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const AccessRequestCooldown = 24 * time.Hour

const (
	MaxAccessRequestMessageLength = 1000
	MaxCommentLength              = 10000
)

type InvitationStatus string

const (
	InvitationStatusPending  InvitationStatus = "pending"
	InvitationStatusAccepted InvitationStatus = "accepted"
	InvitationStatusDeclined InvitationStatus = "declined"
	InvitationStatusRevoked  InvitationStatus = "revoked"
	InvitationStatusExpired  InvitationStatus = "expired"
)

func (s InvitationStatus) Valid() bool {
	switch s {
	case InvitationStatusPending,
		InvitationStatusAccepted,
		InvitationStatusDeclined,
		InvitationStatusRevoked,
		InvitationStatusExpired:
		return true
	default:
		return false
	}
}

type RequestStatus string

const (
	RequestStatusPending  RequestStatus = "pending"
	RequestStatusApproved RequestStatus = "approved"
	RequestStatusDeclined RequestStatus = "declined"
)

func (s RequestStatus) Valid() bool {
	switch s {
	case RequestStatusPending,
		RequestStatusApproved,
		RequestStatusDeclined:
		return true
	default:
		return false
	}
}

type Invitation struct {
	ID              int64
	ProjectID       int64
	ProjectName     string
	NodeID          *int64
	NodeName        *string
	NodeType        *string
	InviterID       *int64
	InviterUsername *string
	InviteeID       int64
	InviteeUsername string
	Role            shared.Role
	Status          InvitationStatus
	CreatedAt       time.Time
	ExpiresAt       time.Time
}

func (i Invitation) CanRespond(now time.Time) bool {
	return i.Status == InvitationStatusPending && i.ExpiresAt.After(now)
}

type AccessRequest struct {
	ID                int64
	ProjectID         int64
	ProjectName       string
	NodeID            *int64
	NodeName          *string
	NodeType          *string
	RequesterID       int64
	RequesterUsername string
	Message           *string
	Status            RequestStatus
	GrantedRole       *shared.Role
	ReviewedBy        *int64
	CreatedAt         time.Time
	ReviewedAt        *time.Time
}

type FileComment struct {
	ID              int64
	SnapshotID      int64
	SnapshotVersion int32
	FileID          int64
	AuthorID        *int64
	AuthorUsername  *string
	Content         string
	CreatedAt       time.Time
}

type ProjectInfo struct {
	ID      int64
	OwnerID int64
	Name    string
}

type NodeInfo struct {
	ID        int64
	ProjectID int64
	Name      string
}

type SnapshotTarget struct {
	SnapshotID int64
	FileID     int64
	ProjectID  int64
}

func ValidateRoleForTarget(role shared.Role, nodeID *int64, field string) error {
	if !role.Valid() {
		return &shared.ValidationError{Field: field, Message: "invalid role"}
	}
	if nodeID != nil && role == shared.RoleAdmin {
		return &shared.ValidationError{Field: field, Message: "admin role cannot be granted on a specific node"}
	}
	return nil
}
