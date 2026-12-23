package storage

import "time"

type UploadStatus string

const (
	UploadStatusPending   UploadStatus = "pending"
	UploadStatusUploaded  UploadStatus = "uploaded"
	UploadStatusCompleted UploadStatus = "completed"
	UploadStatusFailed    UploadStatus = "failed"
	UploadStatusExpired   UploadStatus = "expired"
)

const (
	DefaultUploadTicketTTL = 15 * time.Minute
	DefaultDownloadURLTTL  = 15 * time.Minute
	DefaultPreviewURLTTL   = 15 * time.Minute
)

type UploadTicket struct {
	ID           int64
	ProjectID    int64
	ParentID     *int64
	TargetFileID *int64
	UserID       int64
	CreatedAt    time.Time
	ExpiresAt    time.Time
	Status       UploadStatus
	ObjectKey    string
	Size         int64
	FileName     string
	CompletedAt  *time.Time
}

func (t UploadTicket) CanCompleteAt(now time.Time) bool {
	return (t.Status == UploadStatusPending || t.Status == UploadStatusUploaded) && t.ExpiresAt.After(now)
}
