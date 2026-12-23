package indexing

import (
	"context"
	"time"
)

type Repository interface {
	AcquireNextProcessingJob(ctx context.Context, leaseTTL time.Duration) (AcquiredJob, error)
	GetProcessingJobByID(ctx context.Context, id int64) (ProcessingJob, error)
	CompleteProcessingJob(ctx context.Context, id int64) (ProcessingJob, error)
	FailProcessingJob(ctx context.Context, id int64, errorMessage string) (JobStatus, error)
	ListProcessingJobs(ctx context.Context, filter JobFilter) ([]ProcessingJob, error)
	RetryProcessingJob(ctx context.Context, id int64) (ProcessingJob, error)

	GetFileNodeInfo(ctx context.Context, fileID int64) (FileNodeInfo, error)
	GetSnapshotInfo(ctx context.Context, snapshotID int64) (SnapshotInfo, error)
	GetLatestSnapshotByFileID(ctx context.Context, fileID int64) (SnapshotInfo, error)
	UpdateSnapshotArtifacts(ctx context.Context, snapshotID int64, previewKey, fullTextKey *string) error

	UpdateBlobHashAndSize(ctx context.Context, blobID int64, hash string, size int64) (BlobInfo, error)
	FindDuplicateBlobByOwnerAndHash(ctx context.Context, ownerID int64, hash string, size int64, excludeBlobID int64) (BlobInfo, error)
	SwitchSnapshotBlob(ctx context.Context, snapshotID, newBlobID int64) error
	DeleteBlobByID(ctx context.Context, blobID int64) error

	GetFileContentBySnapshotID(ctx context.Context, snapshotID int64) (FileContent, error)
	UpsertFileContent(ctx context.Context, params UpsertFileContentParams) (FileContent, error)
	SearchAccessibleFiles(ctx context.Context, query SearchQuery) ([]SearchResult, error)
}
