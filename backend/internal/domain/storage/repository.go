package storage

import (
	"context"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type CreateNodeParams struct {
	ProjectID int64
	Name      string
	NodeType  NodeType
	FileKind  *FileKind
	MimeType  *string
	CreatedBy *int64
	ParentID  *int64
}

type CreateUploadTicketParams struct {
	ProjectID    int64
	ParentID     *int64
	TargetFileID *int64
	UserID       int64
	ExpiresAt    time.Time
	ObjectKey    string
	Size         int64
	FileName     string
}

type CreateBlobParams struct {
	OwnerID   int64
	ObjectKey string
	Size      int64
	Hash      *string
}

type CreateSnapshotParams struct {
	FileID            int64
	BlobID            int64
	Version           *int32
	PreviewObjectKey  *string
	FullTextObjectKey *string
	ModifiedBy        *int64
}

type Repository interface {
	GetProjectInfo(ctx context.Context, projectID int64) (ProjectInfo, error)

	CreateNode(ctx context.Context, params CreateNodeParams) (FileNode, error)
	GetNodeByID(ctx context.Context, id int64) (FileNode, error)
	ListFolderChildren(ctx context.Context, projectID int64, parentID *int64) ([]FileNode, error)
	GetFilePath(ctx context.Context, nodeID int64) (string, error)
	HasTrashedAncestor(ctx context.Context, nodeID int64) (bool, error)
	RenameNode(ctx context.Context, id int64, name string) (FileNode, error)
	MoveNode(ctx context.Context, id int64, parentID *int64) (FileNode, error)
	TrashNode(ctx context.Context, id int64) (FileNode, error)
	ListTrashedNodes(ctx context.Context, projectID int64, page shared.Page) ([]FileNode, error)
	RestoreNode(ctx context.Context, id int64) (FileNode, error)
	DeleteNode(ctx context.Context, id int64) error

	ListNodeUserTags(ctx context.Context, nodeID int64) ([]UserTag, error)
	AddUserTag(ctx context.Context, nodeID int64, tag string, createdBy *int64) (UserTag, error)
	RemoveUserTag(ctx context.Context, nodeID int64, tag string) error
	RebuildLatestSnapshotSearchVector(ctx context.Context, fileID int64) error

	AcquireFileLock(ctx context.Context, fileID, userID int64, ttl time.Duration) (int64, error)
	GetActiveFileLock(ctx context.Context, fileID int64) (FileLock, error)
	ReleaseFileLockByHolder(ctx context.Context, fileID, userID int64) (FileLock, error)
	ForceReleaseFileLock(ctx context.Context, fileID int64) (FileLock, error)

	CreateUploadTicket(ctx context.Context, params CreateUploadTicketParams) (UploadTicket, error)
	GetUploadTicketByID(ctx context.Context, id int64) (UploadTicket, error)
	CompleteUploadTicket(ctx context.Context, id int64, targetFileID *int64) (UploadTicket, error)
	FailUploadTicket(ctx context.Context, id int64) (UploadTicket, error)

	CreateBlob(ctx context.Context, params CreateBlobParams) (Blob, error)
	CreateSnapshot(ctx context.Context, params CreateSnapshotParams) (Snapshot, error)
	GetLatestSnapshotByFileID(ctx context.Context, fileID int64) (Snapshot, error)
	GetSnapshotByID(ctx context.Context, id int64) (Snapshot, error)
	ListFileSnapshots(ctx context.Context, fileID int64) ([]Snapshot, error)
	GetFileContentBySnapshotID(ctx context.Context, snapshotID int64) (FileContent, error)
	GetLatestProcessingJobStatus(ctx context.Context, snapshotID int64) (JobStatus, error)
}
