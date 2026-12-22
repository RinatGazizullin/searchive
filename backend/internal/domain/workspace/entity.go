package workspace

import (
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type ProjectType string

const (
	ProjectTypePrivate ProjectType = "private"
	ProjectTypePublic  ProjectType = "public"
)

func (t ProjectType) Valid() bool {
	return t == ProjectTypePrivate || t == ProjectTypePublic
}

type TransferStatus string

const (
	TransferStatusPending  TransferStatus = "pending"
	TransferStatusAccepted TransferStatus = "accepted"
	TransferStatusDeclined TransferStatus = "declined"
	TransferStatusRevoked  TransferStatus = "revoked"
	TransferStatusExpired  TransferStatus = "expired"
)

func (s TransferStatus) Valid() bool {
	switch s {
	case TransferStatusPending,
		TransferStatusAccepted,
		TransferStatusDeclined,
		TransferStatusRevoked,
		TransferStatusExpired:
		return true
	default:
		return false
	}
}

type Project struct {
	ID          int64
	Name        string
	Description *string
	OwnerID     int64
	CreatedAt   time.Time
	ProjectType ProjectType
}

type ProjectListItem struct {
	Project
	OwnerUsername *string
	RoleType      *shared.Role
	JoinedAt      *time.Time
}

type ProjectDetails struct {
	Project
	EffectiveRole shared.Role
}

type ProjectMember struct {
	ProjectID  int64
	UserID     int64
	Username   string
	FirstName  *string
	SecondName *string
	RoleType   shared.Role
	JoinedAt   time.Time
}

type NodeSummary struct {
	ID        int64
	ProjectID int64
	Name      string
	TrashedAt *time.Time
}

type NodeRole struct {
	NodeID     int64
	UserID     int64
	Username   string
	FirstName  *string
	SecondName *string
	RoleType   shared.Role
	JoinedAt   time.Time
}

type SharedNode struct {
	NodeID        int64
	ProjectID     int64
	ProjectName   string
	OwnerUsername string
	NodeName      string
	NodeType      string
	FileKind      *string
	RoleType      shared.Role
	JoinedAt      time.Time
}

type OwnershipTransfer struct {
	ID           int64
	ProjectID    int64
	ProjectName  *string
	FromUserID   int64
	FromUsername *string
	ToUserID     int64
	Status       TransferStatus
	CreatedAt    time.Time
	ExpiresAt    time.Time
	ResolvedAt   *time.Time
}

type SharedBlobRef struct {
	SnapshotID int64
	BlobID     int64
	ObjectKey  string
	Size       int64
	Hash       *string
}

type UserStatus struct {
	ID         int64
	Username   string
	IsDisabled bool
}

type CreateProjectInput struct {
	Name        string
	Description *string
	OwnerID     int64
	ProjectType ProjectType
}

type UpdateProjectInput struct {
	ID                int64
	Name              *string
	UpdateDescription bool
	Description       *string
	ProjectType       *ProjectType
}

type CreateBlobInput struct {
	OwnerID   int64
	ObjectKey string
	Size      int64
	Hash      *string
}
