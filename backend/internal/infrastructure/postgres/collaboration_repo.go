package postgres

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

const latestDeclinedAccessRequestQuery = `
SELECT reviewed_at
FROM access_request
WHERE project_id = $1
  AND node_id IS NOT DISTINCT FROM $2::BIGINT
  AND requester_id = $3
  AND status = 'declined'
  AND reviewed_at IS NOT NULL
ORDER BY reviewed_at DESC, id DESC
LIMIT 1
`

type CollaborationRepository struct {
	pool *pgxpool.Pool
}

var _ domaincollab.Repository = (*CollaborationRepository)(nil)

func NewCollaborationRepository(pool *pgxpool.Pool) *CollaborationRepository {
	return &CollaborationRepository{pool: pool}
}

func (r *CollaborationRepository) GetProjectInfo(ctx context.Context, projectID int64) (domaincollab.ProjectInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	project, err := q.GetProjectByID(ctx, projectID)
	if err != nil {
		return domaincollab.ProjectInfo{}, MapError(err)
	}
	return domaincollab.ProjectInfo{
		ID:      project.ID,
		OwnerID: project.OwnerID,
		Name:    project.Name,
	}, nil
}

func (r *CollaborationRepository) ListProjectAdminUserIDs(ctx context.Context, projectID int64) ([]int64, error) {
	q := QueriesFromContext(ctx, r.pool)
	project, err := q.GetProjectByID(ctx, projectID)
	if err != nil {
		return nil, MapError(err)
	}
	members, err := q.ListProjectMembers(ctx, projectID)
	if err != nil {
		return nil, MapError(err)
	}

	seen := map[int64]struct{}{
		project.OwnerID: {},
	}
	ids := []int64{project.OwnerID}
	for _, member := range members {
		if member.RoleType != db.RoleTypeAdmin {
			continue
		}
		if _, exists := seen[member.UserID]; exists {
			continue
		}
		seen[member.UserID] = struct{}{}
		ids = append(ids, member.UserID)
	}
	return ids, nil
}

func (r *CollaborationRepository) GetNodeInfo(ctx context.Context, nodeID int64) (domaincollab.NodeInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	node, err := q.GetFileNodeByID(ctx, nodeID)
	if err != nil {
		return domaincollab.NodeInfo{}, MapError(err)
	}
	return domaincollab.NodeInfo{
		ID:        node.ID,
		ProjectID: node.ProjectID,
		Name:      node.Name,
	}, nil
}

func (r *CollaborationRepository) GetSnapshotTarget(ctx context.Context, snapshotID int64) (domaincollab.SnapshotTarget, error) {
	q := QueriesFromContext(ctx, r.pool)
	snap, err := q.GetSnapshotByID(ctx, snapshotID)
	if err != nil {
		return domaincollab.SnapshotTarget{}, MapError(err)
	}
	node, err := q.GetFileNodeByID(ctx, snap.FileID)
	if err != nil {
		return domaincollab.SnapshotTarget{}, MapError(err)
	}
	return domaincollab.SnapshotTarget{
		SnapshotID: snap.ID,
		FileID:     snap.FileID,
		ProjectID:  node.ProjectID,
	}, nil
}

func (r *CollaborationRepository) UserExists(ctx context.Context, userID int64) (bool, error) {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, MapError(err)
	}
	return true, nil
}

func (r *CollaborationRepository) CreateInvitation(ctx context.Context, params domaincollab.CreateInvitationParams) (domaincollab.Invitation, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.CreateInvitation(ctx, db.CreateInvitationParams{
		ProjectID: params.ProjectID,
		NodeID:    collabToPgInt8(params.NodeID),
		InviterID: pgtype.Int8{Int64: params.InviterID, Valid: true},
		InviteeID: params.InviteeID,
		Role:      db.RoleType(params.Role),
		ExpiresAt: collabToPgTime(params.ExpiresAt),
	})
	if err != nil {
		return domaincollab.Invitation{}, MapError(err)
	}
	return collabInvitationFromModel(row), nil
}

func (r *CollaborationRepository) GetInvitationByID(ctx context.Context, id int64) (domaincollab.Invitation, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetInvitationByID(ctx, id)
	if err != nil {
		return domaincollab.Invitation{}, MapError(err)
	}
	return collabInvitationFromModel(row), nil
}

func (r *CollaborationRepository) UpdateInvitationStatus(ctx context.Context, id int64, status domaincollab.InvitationStatus) (domaincollab.Invitation, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.UpdateInvitationStatus(ctx, db.UpdateInvitationStatusParams{
		Status: db.InvitationStatus(status),
		ID:     id,
	})
	if err != nil {
		return domaincollab.Invitation{}, MapError(err)
	}
	return collabInvitationFromModel(row), nil
}

func (r *CollaborationRepository) ListIncomingInvitations(ctx context.Context, inviteeID int64, status *domaincollab.InvitationStatus, page shared.Page) ([]domaincollab.Invitation, error) {
	q := QueriesFromContext(ctx, r.pool)
	var nullStatus db.NullInvitationStatus
	if status != nil {
		nullStatus = db.NullInvitationStatus{
			InvitationStatus: db.InvitationStatus(*status),
			Valid:            true,
		}
	}
	rows, err := q.ListIncomingInvitations(ctx, db.ListIncomingInvitationsParams{
		InviteeID:   inviteeID,
		Status:      nullStatus,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domaincollab.Invitation, 0, len(rows))
	for _, row := range rows {
		items = append(items, domaincollab.Invitation{
			ID:              row.ID,
			ProjectID:       row.ProjectID,
			ProjectName:     row.ProjectName,
			NodeID:          collabFromPgInt8(row.NodeID),
			NodeName:        collabFromPgText(row.NodeName),
			NodeType:        collabFromNullNodeType(row.NodeType),
			InviterID:       collabFromPgInt8(row.InviterID),
			InviterUsername: collabFromPgText(row.InviterUsername),
			InviteeID:       row.InviteeID,
			Role:            shared.Role(row.Role),
			Status:          domaincollab.InvitationStatus(row.Status),
			CreatedAt:       row.CreatedAt.Time,
			ExpiresAt:       row.ExpiresAt.Time,
		})
	}
	return items, nil
}

func (r *CollaborationRepository) ListProjectInvitations(ctx context.Context, projectID int64, status *domaincollab.InvitationStatus, page shared.Page) ([]domaincollab.Invitation, error) {
	q := QueriesFromContext(ctx, r.pool)
	var nullStatus db.NullInvitationStatus
	if status != nil {
		nullStatus = db.NullInvitationStatus{
			InvitationStatus: db.InvitationStatus(*status),
			Valid:            true,
		}
	}
	rows, err := q.ListProjectInvitations(ctx, db.ListProjectInvitationsParams{
		ProjectID:   projectID,
		Status:      nullStatus,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domaincollab.Invitation, 0, len(rows))
	for _, row := range rows {
		items = append(items, domaincollab.Invitation{
			ID:              row.ID,
			ProjectID:       row.ProjectID,
			NodeID:          collabFromPgInt8(row.NodeID),
			NodeName:        collabFromPgText(row.NodeName),
			NodeType:        collabFromNullNodeType(row.NodeType),
			InviterID:       collabFromPgInt8(row.InviterID),
			InviteeID:       row.InviteeID,
			InviteeUsername: row.InviteeUsername,
			Role:            shared.Role(row.Role),
			Status:          domaincollab.InvitationStatus(row.Status),
			CreatedAt:       row.CreatedAt.Time,
			ExpiresAt:       row.ExpiresAt.Time,
		})
	}
	return items, nil
}

func (r *CollaborationRepository) UpsertProjectMember(ctx context.Context, projectID, userID int64, role shared.Role) error {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.UpsertProjectMember(ctx, db.UpsertProjectMemberParams{
		ProjectID: projectID,
		UserID:    userID,
		RoleType:  db.RoleType(role),
	})
	return MapError(err)
}

func (r *CollaborationRepository) UpsertNodeRole(ctx context.Context, nodeID, userID int64, role shared.Role) error {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.UpsertNodeRole(ctx, db.UpsertNodeRoleParams{
		NodeID:   nodeID,
		UserID:   userID,
		RoleType: db.RoleType(role),
	})
	return MapError(err)
}

func (r *CollaborationRepository) CreateAccessRequest(ctx context.Context, params domaincollab.CreateAccessRequestParams) (domaincollab.AccessRequest, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.CreateAccessRequest(ctx, db.CreateAccessRequestParams{
		ProjectID:   params.ProjectID,
		NodeID:      collabToPgInt8(params.NodeID),
		RequesterID: params.RequesterID,
		Message:     collabToPgText(params.Message),
	})
	if err != nil {
		return domaincollab.AccessRequest{}, MapError(err)
	}
	return collabRequestFromModel(row), nil
}

func (r *CollaborationRepository) GetAccessRequestByID(ctx context.Context, id int64) (domaincollab.AccessRequest, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetAccessRequestByID(ctx, id)
	if err != nil {
		return domaincollab.AccessRequest{}, MapError(err)
	}
	return collabRequestFromModel(row), nil
}

func (r *CollaborationRepository) GetLatestDeclinedAccessRequestAt(ctx context.Context, projectID int64, nodeID *int64, requesterID int64) (*time.Time, error) {
	exec := ExecutorFromContext(ctx, r.pool)
	var reviewedAt pgtype.Timestamptz
	err := exec.QueryRow(ctx, latestDeclinedAccessRequestQuery, projectID, collabToPgInt8(nodeID), requesterID).Scan(&reviewedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, MapError(err)
	}
	if !reviewedAt.Valid {
		return nil, nil
	}
	ts := reviewedAt.Time
	return &ts, nil
}

func (r *CollaborationRepository) ApproveAccessRequest(ctx context.Context, id int64, grantedRole shared.Role, reviewedBy int64) (domaincollab.AccessRequest, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.ApproveAccessRequest(ctx, db.ApproveAccessRequestParams{
		GrantedRole: db.RoleType(grantedRole),
		ReviewedBy:  reviewedBy,
		ID:          id,
	})
	if err != nil {
		return domaincollab.AccessRequest{}, MapError(err)
	}
	return collabRequestFromModel(row), nil
}

func (r *CollaborationRepository) DeclineAccessRequest(ctx context.Context, id int64, reviewedBy int64) (domaincollab.AccessRequest, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.DeclineAccessRequest(ctx, db.DeclineAccessRequestParams{
		ReviewedBy: reviewedBy,
		ID:         id,
	})
	if err != nil {
		return domaincollab.AccessRequest{}, MapError(err)
	}
	return collabRequestFromModel(row), nil
}

func (r *CollaborationRepository) ListProjectAccessRequests(ctx context.Context, projectID int64, status *domaincollab.RequestStatus, page shared.Page) ([]domaincollab.AccessRequest, error) {
	q := QueriesFromContext(ctx, r.pool)
	var nullStatus db.NullRequestStatus
	if status != nil {
		nullStatus = db.NullRequestStatus{
			RequestStatus: db.RequestStatus(*status),
			Valid:         true,
		}
	}
	rows, err := q.ListProjectAccessRequests(ctx, db.ListProjectAccessRequestsParams{
		ProjectID:   projectID,
		Status:      nullStatus,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domaincollab.AccessRequest, 0, len(rows))
	for _, row := range rows {
		items = append(items, domaincollab.AccessRequest{
			ID:                row.ID,
			ProjectID:         row.ProjectID,
			NodeID:            collabFromPgInt8(row.NodeID),
			NodeName:          collabFromPgText(row.NodeName),
			NodeType:          collabFromNullNodeType(row.NodeType),
			RequesterID:       row.RequesterID,
			RequesterUsername: row.RequesterUsername,
			Message:           collabFromPgText(row.Message),
			Status:            domaincollab.RequestStatus(row.Status),
			GrantedRole:       collabFromNullRole(row.GrantedRole),
			ReviewedBy:        collabFromPgInt8(row.ReviewedBy),
			CreatedAt:         row.CreatedAt.Time,
			ReviewedAt:        collabFromPgTime(row.ReviewedAt),
		})
	}
	return items, nil
}

func (r *CollaborationRepository) ListRequesterAccessRequests(ctx context.Context, requesterID int64, page shared.Page) ([]domaincollab.AccessRequest, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListRequesterAccessRequests(ctx, db.ListRequesterAccessRequestsParams{
		RequesterID: requesterID,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domaincollab.AccessRequest, 0, len(rows))
	for _, row := range rows {
		items = append(items, domaincollab.AccessRequest{
			ID:          row.ID,
			ProjectID:   row.ProjectID,
			ProjectName: row.ProjectName,
			NodeID:      collabFromPgInt8(row.NodeID),
			NodeName:    collabFromPgText(row.NodeName),
			NodeType:    collabFromNullNodeType(row.NodeType),
			RequesterID: row.RequesterID,
			Message:     collabFromPgText(row.Message),
			Status:      domaincollab.RequestStatus(row.Status),
			GrantedRole: collabFromNullRole(row.GrantedRole),
			ReviewedBy:  collabFromPgInt8(row.ReviewedBy),
			CreatedAt:   row.CreatedAt.Time,
			ReviewedAt:  collabFromPgTime(row.ReviewedAt),
		})
	}
	return items, nil
}

func (r *CollaborationRepository) CreateFileComment(ctx context.Context, params domaincollab.CreateCommentParams) (domaincollab.FileComment, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.CreateFileComment(ctx, db.CreateFileCommentParams{
		SnapshotID: params.SnapshotID,
		FileID:     params.FileID,
		AuthorID:   pgtype.Int8{Int64: params.AuthorID, Valid: true},
		Content:    params.Content,
	})
	if err != nil {
		return domaincollab.FileComment{}, MapError(err)
	}
	return collabCommentFromModel(row), nil
}

func (r *CollaborationRepository) GetFileCommentByID(ctx context.Context, id int64) (domaincollab.FileComment, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetFileCommentByID(ctx, id)
	if err != nil {
		return domaincollab.FileComment{}, MapError(err)
	}
	return collabCommentFromModel(row), nil
}

func (r *CollaborationRepository) UpdateFileComment(ctx context.Context, id int64, content string) (domaincollab.FileComment, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.UpdateFileComment(ctx, db.UpdateFileCommentParams{
		Content: content,
		ID:      id,
	})
	if err != nil {
		return domaincollab.FileComment{}, MapError(err)
	}
	return collabCommentFromModel(row), nil
}

func (r *CollaborationRepository) DeleteFileComment(ctx context.Context, id int64) error {
	q := QueriesFromContext(ctx, r.pool)
	return MapError(q.DeleteFileComment(ctx, id))
}

func (r *CollaborationRepository) ListFileComments(ctx context.Context, fileID int64, page shared.Page) ([]domaincollab.FileComment, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListFileComments(ctx, db.ListFileCommentsParams{
		FileID:      fileID,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domaincollab.FileComment, 0, len(rows))
	for _, row := range rows {
		items = append(items, domaincollab.FileComment{
			ID:              row.ID,
			SnapshotID:      row.SnapshotID,
			SnapshotVersion: row.SnapshotVersion,
			FileID:          row.FileID,
			AuthorID:        collabFromPgInt8(row.AuthorID),
			AuthorUsername:  collabFromPgText(row.AuthorUsername),
			Content:         row.Content,
			CreatedAt:       row.CreatedAt.Time,
		})
	}
	return items, nil
}

func (r *CollaborationRepository) ListSnapshotComments(ctx context.Context, snapshotID int64) ([]domaincollab.FileComment, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.ListSnapshotComments(ctx, snapshotID)
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]domaincollab.FileComment, 0, len(rows))
	for _, row := range rows {
		items = append(items, domaincollab.FileComment{
			ID:             row.ID,
			SnapshotID:     row.SnapshotID,
			FileID:         row.FileID,
			AuthorID:       collabFromPgInt8(row.AuthorID),
			AuthorUsername: collabFromPgText(row.AuthorUsername),
			Content:        row.Content,
			CreatedAt:      row.CreatedAt.Time,
		})
	}
	return items, nil
}

func collabInvitationFromModel(row db.Invitation) domaincollab.Invitation {
	return domaincollab.Invitation{
		ID:        row.ID,
		ProjectID: row.ProjectID,
		NodeID:    collabFromPgInt8(row.NodeID),
		InviterID: collabFromPgInt8(row.InviterID),
		InviteeID: row.InviteeID,
		Role:      shared.Role(row.Role),
		Status:    domaincollab.InvitationStatus(row.Status),
		CreatedAt: row.CreatedAt.Time,
		ExpiresAt: row.ExpiresAt.Time,
	}
}

func collabRequestFromModel(row db.AccessRequest) domaincollab.AccessRequest {
	return domaincollab.AccessRequest{
		ID:          row.ID,
		ProjectID:   row.ProjectID,
		NodeID:      collabFromPgInt8(row.NodeID),
		RequesterID: row.RequesterID,
		Message:     collabFromPgText(row.Message),
		Status:      domaincollab.RequestStatus(row.Status),
		GrantedRole: collabFromNullRole(row.GrantedRole),
		ReviewedBy:  collabFromPgInt8(row.ReviewedBy),
		CreatedAt:   row.CreatedAt.Time,
		ReviewedAt:  collabFromPgTime(row.ReviewedAt),
	}
}

func collabCommentFromModel(row db.FileComment) domaincollab.FileComment {
	return domaincollab.FileComment{
		ID:         row.ID,
		SnapshotID: row.SnapshotID,
		FileID:     row.FileID,
		AuthorID:   collabFromPgInt8(row.AuthorID),
		Content:    row.Content,
		CreatedAt:  row.CreatedAt.Time,
	}
}

func collabToPgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func collabFromPgInt8(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	out := v.Int64
	return &out
}

func collabToPgText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func collabFromPgText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	out := v.String
	return &out
}

func collabToPgTime(v *time.Time) pgtype.Timestamptz {
	if v == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *v, Valid: true}
}

func collabFromPgTime(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	out := v.Time
	return &out
}

func collabFromNullRole(v db.NullRoleType) *shared.Role {
	if !v.Valid {
		return nil
	}
	role := shared.Role(v.RoleType)
	return &role
}

func collabFromNullNodeType(v db.NullNodeType) *string {
	if !v.Valid {
		return nil
	}
	nt := string(v.NodeType)
	return &nt
}
