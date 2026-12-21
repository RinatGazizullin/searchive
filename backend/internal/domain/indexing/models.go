package indexing

import (
	"fmt"
	"time"
)

type JobType string

const (
	JobTypeProcessSnapshot JobType = "process_snapshot"
	JobTypeDeleteBlob      JobType = "delete_blob"
)

func (t JobType) Valid() bool {
	return t == JobTypeProcessSnapshot || t == JobTypeDeleteBlob
}

type JobStatus string

const (
	JobStatusPending  JobStatus = "pending"
	JobStatusAcquired JobStatus = "acquired"
	JobStatusDone     JobStatus = "done"
	JobStatusFailed   JobStatus = "failed"
)

func (s JobStatus) Valid() bool {
	switch s {
	case JobStatusPending, JobStatusAcquired, JobStatusDone, JobStatusFailed:
		return true
	default:
		return false
	}
}

type FileKind string

const (
	FileKindDocument FileKind = "document"
	FileKindImage    FileKind = "image"
	FileKindOther    FileKind = "other"
)

func (k FileKind) Valid() bool {
	switch k {
	case FileKindDocument, FileKindImage, FileKindOther:
		return true
	default:
		return false
	}
}

func PreviewObjectKey(snapshotID int64) string {
	return fmt.Sprintf("previews/snapshot_%d.jpg", snapshotID)
}

func FullTextObjectKey(snapshotID int64) string {
	return fmt.Sprintf("fulltext/snapshot_%d.txt", snapshotID)
}

type ProcessingJob struct {
	ID              int64
	JobType         JobType
	SnapshotID      *int64
	BlobID          *int64
	TargetObjectKey *string
	Status          JobStatus
	Attempts        int32
	MaxAttempts     int32
	NextRetryAt     time.Time
	AcquiredAt      *time.Time
	LeaseExpiresAt  *time.Time
	ErrorMessage    *string
	CreatedAt       time.Time
}

type AcquiredJob struct {
	JobID      int64
	JobType    JobType
	SnapshotID *int64
	BlobID     *int64
	ObjectKey  string
	FileID     *int64
}

type FileNodeInfo struct {
	ID        int64
	ProjectID int64
	Name      string
	IsFile    bool
	FileKind  *FileKind
	MimeType  *string
	TrashedAt *time.Time
}

type SnapshotInfo struct {
	SnapshotID        int64
	FileID            int64
	ProjectID         int64
	FileName          string
	FileKind          FileKind
	MimeType          *string
	BlobID            int64
	BlobOwnerID       int64
	BlobObjectKey     string
	BlobSize          int64
	BlobHash          *string
	Version           int32
	PreviewObjectKey  *string
	FullTextObjectKey *string
	ModifiedBy        *int64
	ModifiedAt        time.Time
}

type BlobInfo struct {
	ID        int64
	OwnerID   int64
	ObjectKey string
	Size      int64
	Hash      *string
	RefCount  int32
	CreatedAt time.Time
}

type FileContent struct {
	ID          int64
	SnapshotID  int64
	SnippetText *string
	AutoTags    []string
	TakenAt     *time.Time
	CameraModel *string
	Latitude    *float64
	Longitude   *float64
	CreatedAt   time.Time
}

type UpsertFileContentParams struct {
	SnapshotID  int64
	SnippetText *string
	AutoTags    []string
	TakenAt     *time.Time
	CameraModel *string
	Latitude    *float64
	Longitude   *float64
	FullText    *string
}

type SearchQuery struct {
	UserID    int64
	Query     string
	Exact     bool
	FileKind  *FileKind
	TakenFrom *time.Time
	TakenTo   *time.Time
	Tags      []string
	Limit     int32
}

type SearchResult struct {
	ProjectID        int64
	FileID           int64
	FileName         string
	FileKind         *FileKind
	SnapshotID       int64
	Version          int32
	SnippetText      *string
	SnippetHasMatch  bool
	PreviewObjectKey *string
	PreviewURL       *string
	Rank             float32
	AutoTags         []string
	UserTags         []string
	TakenAt          *time.Time
}

type JobFilter struct {
	Status  *JobStatus
	JobType *JobType
	Limit   int32
	Offset  int32
}
