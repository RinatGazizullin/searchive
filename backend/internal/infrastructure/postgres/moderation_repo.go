package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

type ModerationRepository struct {
	pool *pgxpool.Pool
}

var _ domainmod.Repository = (*ModerationRepository)(nil)

func NewModerationRepository(pool *pgxpool.Pool) *ModerationRepository {
	return &ModerationRepository{pool: pool}
}

func (r *ModerationRepository) GetProjectTarget(ctx context.Context, projectID int64) (domainmod.ProjectTarget, error) {
	q := QueriesFromContext(ctx, r.pool)
	project, err := q.GetProjectByID(ctx, projectID)
	if err != nil {
		return domainmod.ProjectTarget{}, MapError(err)
	}
	return domainmod.ProjectTarget{
		ID:       project.ID,
		OwnerID:  project.OwnerID,
		IsPublic: project.ProjectType == db.ProjectTypePublic,
	}, nil
}

func (r *ModerationRepository) GetFileTarget(ctx context.Context, fileID int64) (domainmod.FileTarget, error) {
	q := QueriesFromContext(ctx, r.pool)
	node, err := q.GetFileNodeByID(ctx, fileID)
	if err != nil {
		return domainmod.FileTarget{}, MapError(err)
	}
	return domainmod.FileTarget{
		ID:        node.ID,
		ProjectID: node.ProjectID,
		Trashed:   node.TrashedAt.Valid,
	}, nil
}

func (r *ModerationRepository) GetSnapshotTarget(ctx context.Context, snapshotID int64) (domainmod.SnapshotTarget, error) {
	q := QueriesFromContext(ctx, r.pool)
	snap, err := q.GetSnapshotByID(ctx, snapshotID)
	if err != nil {
		return domainmod.SnapshotTarget{}, MapError(err)
	}
	node, err := q.GetFileNodeByID(ctx, snap.FileID)
	if err != nil {
		return domainmod.SnapshotTarget{}, MapError(err)
	}
	return domainmod.SnapshotTarget{
		ID:        snap.ID,
		FileID:    snap.FileID,
		ProjectID: node.ProjectID,
	}, nil
}

func (r *ModerationRepository) CreateAbuseReport(ctx context.Context, params domainmod.CreateReportParams) (domainmod.Report, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.CreateAbuseReport(ctx, db.CreateAbuseReportParams{
		ProjectID:  modToPgInt8(params.ProjectID),
		FileID:     modToPgInt8(params.FileID),
		SnapshotID: modToPgInt8(params.SnapshotID),
		ReporterID: modToPgInt8(params.ReporterID),
		Reason:     db.ReasonType(params.Reason),
	})
	if err != nil {
		return domainmod.Report{}, MapError(err)
	}
	return modReportFromModel(row), nil
}

func (r *ModerationRepository) GetAbuseReportByID(ctx context.Context, id int64) (domainmod.Report, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetAbuseReportByID(ctx, id)
	if err != nil {
		return domainmod.Report{}, MapError(err)
	}
	return modReportFromModel(row), nil
}

func (r *ModerationRepository) ListAbuseReportQueue(ctx context.Context, status domainmod.Status, reason *domainmod.Reason, page shared.Page) ([]domainmod.Report, error) {
	q := QueriesFromContext(ctx, r.pool)
	var nullReason db.NullReasonType
	if reason != nil {
		nullReason = db.NullReasonType{
			ReasonType: db.ReasonType(*reason),
			Valid:      true,
		}
	}
	rows, err := q.ListAbuseReportQueue(ctx, db.ListAbuseReportQueueParams{
		Status:      db.AbuseReportStatus(status),
		Reason:      nullReason,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domainmod.Report, 0, len(rows))
	for _, row := range rows {
		items = append(items, domainmod.Report{
			ID:                row.ID,
			ProjectID:         modFromPgInt8(row.ProjectID),
			ProjectName:       modFromPgText(row.ProjectName),
			FileID:            modFromPgInt8(row.FileID),
			FileName:          modFromPgText(row.FileName),
			SnapshotID:        modFromPgInt8(row.SnapshotID),
			ReporterID:        modFromPgInt8(row.ReporterID),
			ReporterUsername:  modFromPgText(row.ReporterUsername),
			Reason:            domainmod.Reason(row.Reason),
			Status:            domainmod.Status(row.Status),
			ModeratorID:       modFromPgInt8(row.ModeratorID),
			ModeratorUsername: modFromPgText(row.ModeratorUsername),
			Decision:          modFromNullDecision(row.Decision),
			ResolutionActions: modFromActions(row.ResolutionActions),
			Resolution:        modFromPgText(row.Resolution),
			CreatedAt:         row.CreatedAt.Time,
			ResolvedAt:        modFromPgTime(row.ResolvedAt),
		})
	}
	return items, nil
}

func (r *ModerationRepository) ClaimAbuseReport(ctx context.Context, reportID, moderatorID int64) (domainmod.Report, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.ClaimAbuseReport(ctx, db.ClaimAbuseReportParams{
		ModeratorID: moderatorID,
		ID:          reportID,
	})
	if err != nil {
		return domainmod.Report{}, MapError(err)
	}
	return modReportFromModel(row), nil
}

func (r *ModerationRepository) ResolveAbuseReport(ctx context.Context, params domainmod.ResolveReportParams) (domainmod.Report, error) {
	q := QueriesFromContext(ctx, r.pool)
	dbActions := make([]db.ModerationAction, 0, len(params.ResolutionActions))
	for _, action := range params.ResolutionActions {
		dbActions = append(dbActions, db.ModerationAction(action))
	}
	row, err := q.ResolveAbuseReport(ctx, db.ResolveAbuseReportParams{
		ModeratorID:       params.ModeratorID,
		Decision:          db.ReportDecision(params.Decision),
		ResolutionActions: dbActions,
		Resolution:        modToPgText(params.Resolution),
		ID:                params.ReportID,
	})
	if err != nil {
		return domainmod.Report{}, MapError(err)
	}
	return modReportFromModel(row), nil
}

func (r *ModerationRepository) SetProjectPublic(ctx context.Context, projectID int64, isPublic bool) error {
	q := QueriesFromContext(ctx, r.pool)
	projectType := db.ProjectTypePrivate
	if isPublic {
		projectType = db.ProjectTypePublic
	}
	_, err := q.UpdateProject(ctx, db.UpdateProjectParams{
		ProjectType: db.NullProjectType{
			ProjectType: projectType,
			Valid:       true,
		},
		ID: projectID,
	})
	return MapError(err)
}

func (r *ModerationRepository) TrashFile(ctx context.Context, fileID int64) error {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.TrashFileNode(ctx, fileID)
	return MapError(err)
}

func (r *ModerationRepository) RestoreFile(ctx context.Context, fileID int64) error {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.RestoreFileNode(ctx, fileID)
	return MapError(err)
}

func (r *ModerationRepository) GetUserSystemRole(ctx context.Context, userID int64) (shared.SystemRole, error) {
	q := QueriesFromContext(ctx, r.pool)
	u, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return "", MapError(err)
	}
	return shared.SystemRole(u.SystemRole), nil
}

func (r *ModerationRepository) DisableUserAndRevokeSessions(ctx context.Context, userID int64) error {
	q := QueriesFromContext(ctx, r.pool)
	if _, err := q.SetUserDisabled(ctx, db.SetUserDisabledParams{
		IsDisabled: true,
		ID:         userID,
	}); err != nil {
		return MapError(err)
	}
	if err := q.RevokeAllUserSessions(ctx, userID); err != nil {
		return MapError(err)
	}
	return nil
}

func modReportFromModel(row db.AbuseReport) domainmod.Report {
	return domainmod.Report{
		ID:                row.ID,
		ProjectID:         modFromPgInt8(row.ProjectID),
		FileID:            modFromPgInt8(row.FileID),
		SnapshotID:        modFromPgInt8(row.SnapshotID),
		ReporterID:        modFromPgInt8(row.ReporterID),
		Reason:            domainmod.Reason(row.Reason),
		Status:            domainmod.Status(row.Status),
		ModeratorID:       modFromPgInt8(row.ModeratorID),
		Decision:          modFromNullDecision(row.Decision),
		ResolutionActions: modFromActions(row.ResolutionActions),
		Resolution:        modFromPgText(row.Resolution),
		CreatedAt:         row.CreatedAt.Time,
		ResolvedAt:        modFromPgTime(row.ResolvedAt),
	}
}

func modToPgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func modFromPgInt8(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	out := v.Int64
	return &out
}

func modToPgText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func modFromPgText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	out := v.String
	return &out
}

func modFromPgTime(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	out := v.Time
	return &out
}

func modFromNullDecision(v db.NullReportDecision) *domainmod.Decision {
	if !v.Valid {
		return nil
	}
	d := domainmod.Decision(v.ReportDecision)
	return &d
}

func modFromActions(actions []db.ModerationAction) []domainmod.Action {
	out := make([]domainmod.Action, 0, len(actions))
	for _, a := range actions {
		out = append(out, domainmod.Action(a))
	}
	return out
}
