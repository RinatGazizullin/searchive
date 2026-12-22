package moderation

import (
	"context"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type CreateReportParams struct {
	ProjectID  *int64
	FileID     *int64
	SnapshotID *int64
	ReporterID *int64
	Reason     Reason
}

type ResolveReportParams struct {
	ReportID          int64
	ModeratorID       int64
	Decision          Decision
	ResolutionActions []Action
	Resolution        *string
}

type Repository interface {
	GetProjectTarget(ctx context.Context, projectID int64) (ProjectTarget, error)
	GetFileTarget(ctx context.Context, fileID int64) (FileTarget, error)
	GetSnapshotTarget(ctx context.Context, snapshotID int64) (SnapshotTarget, error)

	CreateAbuseReport(ctx context.Context, params CreateReportParams) (Report, error)
	GetAbuseReportByID(ctx context.Context, id int64) (Report, error)
	ListAbuseReportQueue(ctx context.Context, status Status, reason *Reason, page shared.Page) ([]Report, error)
	ClaimAbuseReport(ctx context.Context, reportID, moderatorID int64) (Report, error)
	ResolveAbuseReport(ctx context.Context, params ResolveReportParams) (Report, error)

	SetProjectPublic(ctx context.Context, projectID int64, isPublic bool) error
	TrashFile(ctx context.Context, fileID int64) error
	RestoreFile(ctx context.Context, fileID int64) error
	GetUserSystemRole(ctx context.Context, userID int64) (shared.SystemRole, error)
	DisableUserAndRevokeSessions(ctx context.Context, userID int64) error
}
