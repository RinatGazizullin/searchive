package workspace

import (
	"context"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type Repository interface {
	CreateProject(ctx context.Context, input CreateProjectInput) (Project, error)
	GetProjectByID(ctx context.Context, id int64) (Project, error)
	UpdateProject(ctx context.Context, input UpdateProjectInput) (Project, error)
	DeleteProject(ctx context.Context, id int64) error
	ListUserOwnedProjects(ctx context.Context, ownerID int64, page shared.Page) ([]ProjectListItem, error)
	ListUserMemberProjects(ctx context.Context, userID int64, page shared.Page) ([]ProjectListItem, error)
	ListPublicProjects(ctx context.Context, page shared.Page) ([]ProjectListItem, error)

	GetEffectiveProjectRole(ctx context.Context, projectID, userID int64) (shared.Role, error)
	GetEffectiveNodeRole(ctx context.Context, nodeID, userID int64) (shared.Role, error)
	GetNodeSummary(ctx context.Context, nodeID int64) (NodeSummary, error)
	HasAbuseReportForProject(ctx context.Context, projectID int64) (bool, error)

	ListProjectMembers(ctx context.Context, projectID int64) ([]ProjectMember, error)
	GetProjectMember(ctx context.Context, projectID, userID int64) (ProjectMember, error)
	UpsertProjectMember(ctx context.Context, projectID, userID int64, role shared.Role) (ProjectMember, error)
	UpdateProjectMemberRole(ctx context.Context, projectID, userID int64, role shared.Role) (ProjectMember, error)
	RemoveProjectMember(ctx context.Context, projectID, userID int64) error

	ListNodeRoles(ctx context.Context, nodeID int64) ([]NodeRole, error)
	ListUserSharedNodes(ctx context.Context, userID int64) ([]SharedNode, error)
	GetNodeRole(ctx context.Context, nodeID, userID int64) (NodeRole, error)
	UpsertNodeRole(ctx context.Context, nodeID, userID int64, role shared.Role) (NodeRole, error)
	DeleteNodeRole(ctx context.Context, nodeID, userID int64) error

	GetUserStatus(ctx context.Context, userID int64) (UserStatus, error)
	GetProjectStorageBytes(ctx context.Context, projectID int64) (int64, error)
	CreateOwnershipTransfer(ctx context.Context, projectID, fromUserID, toUserID int64, expiresAt *time.Time) (OwnershipTransfer, error)
	GetOwnershipTransferByID(ctx context.Context, id int64) (OwnershipTransfer, error)
	ListIncomingOwnershipTransfers(ctx context.Context, toUserID int64, status *TransferStatus) ([]OwnershipTransfer, error)
	ResolveOwnershipTransfer(ctx context.Context, id int64, status TransferStatus) (OwnershipTransfer, error)
	UpdateProjectOwner(ctx context.Context, projectID, newOwnerID int64) (Project, error)
	TransferProjectExclusiveBlobs(ctx context.Context, projectID, newOwnerID int64) error
	ListProjectSharedBlobs(ctx context.Context, projectID int64) ([]SharedBlobRef, error)
	CreateBlob(ctx context.Context, input CreateBlobInput) (int64, error)
	SwitchSnapshotBlob(ctx context.Context, snapshotID, newBlobID int64) error
}

type ObjectKeyGenerator interface {
	GenerateObjectKey(prefix string) (string, error)
}
