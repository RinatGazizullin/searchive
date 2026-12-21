package storage

import "time"

type JobStatus string

const (
	JobStatusPending  JobStatus = "pending"
	JobStatusAcquired JobStatus = "acquired"
	JobStatusDone     JobStatus = "done"
	JobStatusFailed   JobStatus = "failed"
)

type Blob struct {
	ID        int64
	OwnerID   int64
	ObjectKey string
	Size      int64
	Hash      *string
	RefCount  int32
	CreatedAt time.Time
}

type Snapshot struct {
	ID                 int64
	FileID             int64
	BlobID             int64
	Version            int32
	Size               int64
	Hash               *string
	PreviewObjectKey   *string
	FullTextObjectKey  *string
	BlobObjectKey      string
	ModifiedAt         time.Time
	ModifiedBy         *int64
	ModifiedByUsername *string
}

func (s Snapshot) HasPreview() bool {
	return s.PreviewObjectKey != nil && *s.PreviewObjectKey != ""
}

type FileContent struct {
	SnapshotID  int64
	SnippetText *string
	AutoTags    []string
	TakenAt     *time.Time
	CameraModel *string
	Latitude    *float64
	Longitude   *float64
	CreatedAt   time.Time
}
