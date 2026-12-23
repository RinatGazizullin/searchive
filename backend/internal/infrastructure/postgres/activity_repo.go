package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

const countUnreadNotificationsQuery = `
SELECT COUNT(*)::INT
FROM activity_log
WHERE target_user_ids @> ARRAY[$1::BIGINT]
  AND created_at > $2::TIMESTAMPTZ
`

type ActivityRepository struct {
	pool *pgxpool.Pool
}

var _ domainactivity.Repository = (*ActivityRepository)(nil)

func NewActivityRepository(pool *pgxpool.Pool) *ActivityRepository {
	return &ActivityRepository{pool: pool}
}

func (r *ActivityRepository) Create(ctx context.Context, params domainactivity.RecordParams) (domainactivity.Event, error) {
	q := QueriesFromContext(ctx, r.pool)
	targets := params.TargetUserIDs
	if targets == nil {
		targets = []int64{}
	}
	var details []byte
	if len(params.Details) > 0 {
		details = []byte(params.Details)
	}
	row, err := q.CreateActivityLog(ctx, db.CreateActivityLogParams{
		ProjectID:     activityToPgInt8(params.ProjectID),
		FileID:        activityToPgInt8(params.FileID),
		UserID:        activityToPgInt8(params.UserID),
		TargetUserIds: targets,
		Action:        params.Action,
		Details:       details,
	})
	if err != nil {
		return domainactivity.Event{}, MapError(err)
	}
	return activityEventFromLog(row), nil
}

func (r *ActivityRepository) GetUserSyncFeed(ctx context.Context, userID int64, since time.Time, limit int32) ([]domainactivity.Event, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.GetUserSyncFeed(ctx, db.GetUserSyncFeedParams{
		UserID:     userID,
		Since:      pgtype.Timestamptz{Time: since, Valid: true},
		LimitCount: limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	events := make([]domainactivity.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, domainactivity.Event{
			ID:            row.ID,
			ProjectID:     activityFromPgInt8(row.ProjectID),
			ProjectName:   activityFromPgText(row.ProjectName),
			FileID:        activityFromPgInt8(row.FileID),
			FileName:      activityFromPgText(row.FileName),
			NodeType:      activityFromNullNodeType(row.NodeType),
			UserID:        activityFromPgInt8(row.UserID),
			ActorUsername: activityFromPgText(row.ActorUsername),
			TargetUserIDs: activityNormalizeSlice(row.TargetUserIds),
			Action:        row.Action,
			Details:       activityRawJSON(row.Details),
			CreatedAt:     row.CreatedAt.Time,
		})
	}
	return events, nil
}

func (r *ActivityRepository) GetUserNotificationsReadAt(ctx context.Context, userID int64) (time.Time, error) {
	q := QueriesFromContext(ctx, r.pool)
	user, err := q.GetUserByID(ctx, userID)
	if err != nil {
		return time.Time{}, MapError(err)
	}
	return user.NotificationsReadAt.Time, nil
}

func (r *ActivityRepository) CountUnreadTargetedNotifications(ctx context.Context, userID int64, since time.Time) (int, error) {
	exec := ExecutorFromContext(ctx, r.pool)
	var count int
	err := exec.QueryRow(ctx, countUnreadNotificationsQuery, userID, pgtype.Timestamptz{Time: since, Valid: true}).Scan(&count)
	if err != nil {
		return 0, MapError(err)
	}
	return count, nil
}

func (r *ActivityRepository) ListFileActivity(ctx context.Context, fileID int64, page shared.Page) ([]domainactivity.Event, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListFileActivity(ctx, db.ListFileActivityParams{
		FileID:      fileID,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	events := make([]domainactivity.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, domainactivity.Event{
			ID:            row.ID,
			ProjectID:     activityFromPgInt8(row.ProjectID),
			ProjectName:   activityFromPgText(row.ProjectName),
			FileID:        activityFromPgInt8(row.FileID),
			FileName:      activityFromPgText(row.FileName),
			NodeType:      activityFromNullNodeType(row.NodeType),
			UserID:        activityFromPgInt8(row.UserID),
			ActorUsername: activityFromPgText(row.ActorUsername),
			TargetUserIDs: activityNormalizeSlice(row.TargetUserIds),
			Action:        row.Action,
			Details:       activityRawJSON(row.Details),
			CreatedAt:     row.CreatedAt.Time,
		})
	}
	return events, nil
}

func (r *ActivityRepository) ListProjectActivity(ctx context.Context, projectID int64, page shared.Page) ([]domainactivity.Event, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListProjectActivity(ctx, db.ListProjectActivityParams{
		ProjectID:   projectID,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	events := make([]domainactivity.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, domainactivity.Event{
			ID:            row.ID,
			ProjectID:     activityFromPgInt8(row.ProjectID),
			ProjectName:   activityFromPgText(row.ProjectName),
			FileID:        activityFromPgInt8(row.FileID),
			FileName:      activityFromPgText(row.FileName),
			NodeType:      activityFromNullNodeType(row.NodeType),
			UserID:        activityFromPgInt8(row.UserID),
			ActorUsername: activityFromPgText(row.ActorUsername),
			TargetUserIDs: activityNormalizeSlice(row.TargetUserIds),
			Action:        row.Action,
			Details:       activityRawJSON(row.Details),
			CreatedAt:     row.CreatedAt.Time,
		})
	}
	return events, nil
}

func (r *ActivityRepository) ListGlobalActivity(ctx context.Context, filter domainactivity.GlobalFilter) ([]domainactivity.Event, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListGlobalActivity(ctx, db.ListGlobalActivityParams{
		Action:      activityToPgText(filter.Action),
		UserID:      activityToPgInt8(filter.UserID),
		ProjectID:   activityToPgInt8(filter.ProjectID),
		FromTime:    activityToPgTime(filter.FromTime),
		ToTime:      activityToPgTime(filter.ToTime),
		OffsetCount: filter.Page.Offset,
		LimitCount:  filter.Page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	events := make([]domainactivity.Event, 0, len(rows))
	for _, row := range rows {
		events = append(events, domainactivity.Event{
			ID:            row.ID,
			ProjectID:     activityFromPgInt8(row.ProjectID),
			ProjectName:   activityFromPgText(row.ProjectName),
			FileID:        activityFromPgInt8(row.FileID),
			FileName:      activityFromPgText(row.FileName),
			NodeType:      activityFromNullNodeType(row.NodeType),
			UserID:        activityFromPgInt8(row.UserID),
			ActorUsername: activityFromPgText(row.ActorUsername),
			TargetUserIDs: activityNormalizeSlice(row.TargetUserIds),
			Action:        row.Action,
			Details:       activityRawJSON(row.Details),
			CreatedAt:     row.CreatedAt.Time,
		})
	}
	return events, nil
}

func (r *ActivityRepository) ListAdminLoginAudit(ctx context.Context, page shared.Page) ([]domainactivity.AdminLoginAudit, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListAdminLoginAudit(ctx, db.ListAdminLoginAuditParams{
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domainactivity.AdminLoginAudit, 0, len(rows))
	for _, row := range rows {
		items = append(items, domainactivity.AdminLoginAudit{
			ID:            row.ID,
			UserID:        activityFromPgInt8(row.UserID),
			ActorUsername: activityFromPgText(row.ActorUsername),
			Details:       activityRawJSON(row.Details),
			CreatedAt:     row.CreatedAt.Time,
		})
	}
	return items, nil
}

func activityEventFromLog(row db.ActivityLog) domainactivity.Event {
	return domainactivity.Event{
		ID:            row.ID,
		ProjectID:     activityFromPgInt8(row.ProjectID),
		FileID:        activityFromPgInt8(row.FileID),
		UserID:        activityFromPgInt8(row.UserID),
		TargetUserIDs: activityNormalizeSlice(row.TargetUserIds),
		Action:        row.Action,
		Details:       activityRawJSON(row.Details),
		CreatedAt:     row.CreatedAt.Time,
	}
}

func activityToPgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func activityFromPgInt8(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	out := v.Int64
	return &out
}

func activityToPgText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func activityFromPgText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	out := v.String
	return &out
}

func activityFromNullNodeType(v db.NullNodeType) *string {
	if !v.Valid {
		return nil
	}
	out := string(v.NodeType)
	return &out
}

func activityToPgTime(v *time.Time) pgtype.Timestamptz {
	if v == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *v, Valid: true}
}

func activityNormalizeSlice(ids []int64) []int64 {
	if ids == nil {
		return []int64{}
	}
	return ids
}

func activityRawJSON(raw []byte) json.RawMessage {
	if len(raw) == 0 {
		return nil
	}
	out := make(json.RawMessage, len(raw))
	copy(out, raw)
	return out
}
