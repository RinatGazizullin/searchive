package collaboration

import (
	"context"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type CreateInvitationParams struct {
	ProjectID int64
	NodeID    *int64
	InviterID int64
	InviteeID int64
	Role      shared.Role
	ExpiresAt *time.Time
}

type CreateAccessRequestParams struct {
	ProjectID   int64
	NodeID      *int64
	RequesterID int64
	Message     *string
}

type CreateCommentParams struct {
	SnapshotID int64
	FileID     int64
	AuthorID   int64
	Content    string
}

type Repository interface {
	GetProjectInfo(ctx context.Context, projectID int64) (ProjectInfo, error)
	ListProjectAdminUserIDs(ctx context.Context, projectID int64) ([]int64, error)
	GetNodeInfo(ctx context.Context, nodeID int64) (NodeInfo, error)
	GetSnapshotTarget(ctx context.Context, snapshotID int64) (SnapshotTarget, error)
	UserExists(ctx context.Context, userID int64) (bool, error)

	CreateInvitation(ctx context.Context, params CreateInvitationParams) (Invitation, error)
	GetInvitationByID(ctx context.Context, id int64) (Invitation, error)
	UpdateInvitationStatus(ctx context.Context, id int64, status InvitationStatus) (Invitation, error)
	ListIncomingInvitations(ctx context.Context, inviteeID int64, status *InvitationStatus, page shared.Page) ([]Invitation, error)
	ListProjectInvitations(ctx context.Context, projectID int64, status *InvitationStatus, page shared.Page) ([]Invitation, error)

	UpsertProjectMember(ctx context.Context, projectID, userID int64, role shared.Role) error
	UpsertNodeRole(ctx context.Context, nodeID, userID int64, role shared.Role) error

	CreateAccessRequest(ctx context.Context, params CreateAccessRequestParams) (AccessRequest, error)
	GetAccessRequestByID(ctx context.Context, id int64) (AccessRequest, error)
	GetLatestDeclinedAccessRequestAt(ctx context.Context, projectID int64, nodeID *int64, requesterID int64) (*time.Time, error)
	ApproveAccessRequest(ctx context.Context, id int64, grantedRole shared.Role, reviewedBy int64) (AccessRequest, error)
	DeclineAccessRequest(ctx context.Context, id int64, reviewedBy int64) (AccessRequest, error)
	ListProjectAccessRequests(ctx context.Context, projectID int64, status *RequestStatus, page shared.Page) ([]AccessRequest, error)
	ListRequesterAccessRequests(ctx context.Context, requesterID int64, page shared.Page) ([]AccessRequest, error)

	CreateFileComment(ctx context.Context, params CreateCommentParams) (FileComment, error)
	GetFileCommentByID(ctx context.Context, id int64) (FileComment, error)
	UpdateFileComment(ctx context.Context, id int64, content string) (FileComment, error)
	DeleteFileComment(ctx context.Context, id int64) error
	ListFileComments(ctx context.Context, fileID int64, page shared.Page) ([]FileComment, error)
	ListSnapshotComments(ctx context.Context, snapshotID int64) ([]FileComment, error)
}
