package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

type WorkspaceRepository struct {
	pool *pgxpool.Pool
}

var _ workspace.Repository = (*WorkspaceRepository)(nil)

func NewWorkspaceRepository(pool *pgxpool.Pool) *WorkspaceRepository {
	return &WorkspaceRepository{pool: pool}
}

func (r *WorkspaceRepository) CreateProject(ctx context.Context, input workspace.CreateProjectInput) (workspace.Project, error) {
	var ptype db.NullProjectType
	if input.ProjectType != "" {
		ptype = db.NullProjectType{
			ProjectType: db.ProjectType(input.ProjectType),
			Valid:       true,
		}
	}
	row, err := QueriesFromContext(ctx, r.pool).CreateProject(ctx, db.CreateProjectParams{
		Name:        input.Name,
		Description: idToPGText(input.Description),
		OwnerID:     input.OwnerID,
		ProjectType: ptype,
	})
	if err != nil {
		return workspace.Project{}, MapError(err)
	}
	return mapProject(row), nil
}

func (r *WorkspaceRepository) GetProjectByID(ctx context.Context, id int64) (workspace.Project, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetProjectByID(ctx, id)
	if err != nil {
		return workspace.Project{}, MapError(err)
	}
	return mapProject(row), nil
}

func (r *WorkspaceRepository) UpdateProject(ctx context.Context, input workspace.UpdateProjectInput) (workspace.Project, error) {
	var ptype db.NullProjectType
	if input.ProjectType != nil {
		ptype = db.NullProjectType{
			ProjectType: db.ProjectType(*input.ProjectType),
			Valid:       true,
		}
	}
	row, err := QueriesFromContext(ctx, r.pool).UpdateProject(ctx, db.UpdateProjectParams{
		Name:              idToPGText(input.Name),
		UpdateDescription: input.UpdateDescription,
		Description:       idToPGText(input.Description),
		ProjectType:       ptype,
		ID:                input.ID,
	})
	if err != nil {
		return workspace.Project{}, MapError(err)
	}
	return mapProject(row), nil
}

func (r *WorkspaceRepository) DeleteProject(ctx context.Context, id int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).DeleteProject(ctx, id))
}

func (r *WorkspaceRepository) HasAbuseReportForProject(ctx context.Context, projectID int64) (bool, error) {
	var exists bool
	err := ExecutorFromContext(ctx, r.pool).QueryRow(
		ctx,
		`SELECT EXISTS (SELECT 1 FROM abuse_report WHERE project_id = $1)`,
		projectID,
	).Scan(&exists)
	if err != nil {
		return false, MapError(err)
	}
	return exists, nil
}

func (r *WorkspaceRepository) ListUserOwnedProjects(ctx context.Context, ownerID int64, page shared.Page) ([]workspace.ProjectListItem, error) {
	p := page.Normalize(50, 200)
	rows, err := QueriesFromContext(ctx, r.pool).ListUserOwnedProjects(ctx, db.ListUserOwnedProjectsParams{
		OwnerID:     ownerID,
		OffsetCount: p.Offset,
		LimitCount:  p.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]workspace.ProjectListItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, workspace.ProjectListItem{
			Project: mapProject(row),
		})
	}
	return items, nil
}

func (r *WorkspaceRepository) ListUserMemberProjects(ctx context.Context, userID int64, page shared.Page) ([]workspace.ProjectListItem, error) {
	p := page.Normalize(50, 200)
	rows, err := QueriesFromContext(ctx, r.pool).ListUserMemberProjects(ctx, db.ListUserMemberProjectsParams{
		UserID:      userID,
		OffsetCount: p.Offset,
		LimitCount:  p.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]workspace.ProjectListItem, 0, len(rows))
	for _, row := range rows {
		role := shared.Role(row.RoleType)
		joined := row.JoinedAt.Time
		items = append(items, workspace.ProjectListItem{
			Project: workspace.Project{
				ID:          row.ID,
				Name:        row.Name,
				Description: idFromPGText(row.Description),
				OwnerID:     row.OwnerID,
				CreatedAt:   row.CreatedAt.Time,
				ProjectType: workspace.ProjectType(row.ProjectType),
			},
			RoleType: &role,
			JoinedAt: &joined,
		})
	}
	return items, nil
}

func (r *WorkspaceRepository) ListPublicProjects(ctx context.Context, page shared.Page) ([]workspace.ProjectListItem, error) {
	p := page.Normalize(50, 200)
	rows, err := QueriesFromContext(ctx, r.pool).ListPublicProjects(ctx, db.ListPublicProjectsParams{
		OffsetCount: p.Offset,
		LimitCount:  p.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]workspace.ProjectListItem, 0, len(rows))
	for _, row := range rows {
		ownerUsername := row.OwnerUsername
		items = append(items, workspace.ProjectListItem{
			Project: workspace.Project{
				ID:          row.ID,
				Name:        row.Name,
				Description: idFromPGText(row.Description),
				OwnerID:     row.OwnerID,
				CreatedAt:   row.CreatedAt.Time,
				ProjectType: workspace.ProjectType(row.ProjectType),
			},
			OwnerUsername: &ownerUsername,
		})
	}
	return items, nil
}

func (r *WorkspaceRepository) GetEffectiveProjectRole(ctx context.Context, projectID, userID int64) (shared.Role, error) {
	role, err := QueriesFromContext(ctx, r.pool).GetEffectiveProjectRole(ctx, db.GetEffectiveProjectRoleParams{
		ProjectID: projectID,
		UserID:    userID,
	})
	if err != nil {
		return "", MapError(err)
	}
	return shared.Role(role), nil
}

func (r *WorkspaceRepository) GetEffectiveNodeRole(ctx context.Context, nodeID, userID int64) (shared.Role, error) {
	role, err := QueriesFromContext(ctx, r.pool).GetEffectiveNodeRole(ctx, db.GetEffectiveNodeRoleParams{
		NodeID: nodeID,
		UserID: userID,
	})
	if err != nil {
		return "", MapError(err)
	}
	return shared.Role(role), nil
}

func (r *WorkspaceRepository) GetNodeSummary(ctx context.Context, nodeID int64) (workspace.NodeSummary, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetFileNodeByID(ctx, nodeID)
	if err != nil {
		return workspace.NodeSummary{}, MapError(err)
	}
	return workspace.NodeSummary{
		ID:        row.ID,
		ProjectID: row.ProjectID,
		Name:      row.Name,
		TrashedAt: idFromPGTimestamptz(row.TrashedAt),
	}, nil
}

func (r *WorkspaceRepository) ListProjectMembers(ctx context.Context, projectID int64) ([]workspace.ProjectMember, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListProjectMembers(ctx, projectID)
	if err != nil {
		return nil, MapError(err)
	}
	members := make([]workspace.ProjectMember, 0, len(rows))
	for _, row := range rows {
		members = append(members, workspace.ProjectMember{
			ProjectID:  row.ProjectID,
			UserID:     row.UserID,
			Username:   row.Username,
			FirstName:  idFromPGText(row.FirstName),
			SecondName: idFromPGText(row.SecondName),
			RoleType:   shared.Role(row.RoleType),
			JoinedAt:   row.JoinedAt.Time,
		})
	}
	return members, nil
}

func (r *WorkspaceRepository) GetProjectMember(ctx context.Context, projectID, userID int64) (workspace.ProjectMember, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetProjectMember(ctx, db.GetProjectMemberParams{
		ProjectID: projectID,
		UserID:    userID,
	})
	if err != nil {
		return workspace.ProjectMember{}, MapError(err)
	}
	return r.enrichProjectMember(ctx, q, row)
}

func (r *WorkspaceRepository) UpsertProjectMember(ctx context.Context, projectID, userID int64, role shared.Role) (workspace.ProjectMember, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.UpsertProjectMember(ctx, db.UpsertProjectMemberParams{
		ProjectID: projectID,
		UserID:    userID,
		RoleType:  db.RoleType(role),
	})
	if err != nil {
		return workspace.ProjectMember{}, MapError(err)
	}
	return r.enrichProjectMember(ctx, q, row)
}

func (r *WorkspaceRepository) UpdateProjectMemberRole(ctx context.Context, projectID, userID int64, role shared.Role) (workspace.ProjectMember, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.UpdateProjectMemberRole(ctx, db.UpdateProjectMemberRoleParams{
		RoleType:  db.RoleType(role),
		ProjectID: projectID,
		UserID:    userID,
	})
	if err != nil {
		return workspace.ProjectMember{}, MapError(err)
	}
	return r.enrichProjectMember(ctx, q, row)
}

func (r *WorkspaceRepository) RemoveProjectMember(ctx context.Context, projectID, userID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).RemoveProjectMember(ctx, db.RemoveProjectMemberParams{
		ProjectID: projectID,
		UserID:    userID,
	}))
}

func (r *WorkspaceRepository) ListNodeRoles(ctx context.Context, nodeID int64) ([]workspace.NodeRole, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListNodeRoles(ctx, nodeID)
	if err != nil {
		return nil, MapError(err)
	}
	roles := make([]workspace.NodeRole, 0, len(rows))
	for _, row := range rows {
		roles = append(roles, workspace.NodeRole{
			NodeID:     row.NodeID,
			UserID:     row.UserID,
			Username:   row.Username,
			FirstName:  idFromPGText(row.FirstName),
			SecondName: idFromPGText(row.SecondName),
			RoleType:   shared.Role(row.RoleType),
			JoinedAt:   row.JoinedAt.Time,
		})
	}
	return roles, nil
}

func (r *WorkspaceRepository) ListUserSharedNodes(ctx context.Context, userID int64) ([]workspace.SharedNode, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListUserNodeRoles(ctx, userID)
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]workspace.SharedNode, 0, len(rows))
	for _, row := range rows {
		var kind *string
		if row.FileKind.Valid {
			k := string(row.FileKind.FileKind)
			kind = &k
		}
		items = append(items, workspace.SharedNode{
			NodeID:        row.NodeID,
			ProjectID:     row.ProjectID,
			ProjectName:   row.ProjectName,
			OwnerUsername: row.OwnerUsername,
			NodeName:      row.NodeName,
			NodeType:      string(row.NodeType),
			FileKind:      kind,
			RoleType:      shared.Role(row.RoleType),
			JoinedAt:      row.JoinedAt.Time,
		})
	}
	return items, nil
}

func (r *WorkspaceRepository) GetNodeRole(ctx context.Context, nodeID, userID int64) (workspace.NodeRole, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetNodeRole(ctx, db.GetNodeRoleParams{
		NodeID: nodeID,
		UserID: userID,
	})
	if err != nil {
		return workspace.NodeRole{}, MapError(err)
	}
	return r.enrichNodeRole(ctx, q, row)
}

func (r *WorkspaceRepository) UpsertNodeRole(ctx context.Context, nodeID, userID int64, role shared.Role) (workspace.NodeRole, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.UpsertNodeRole(ctx, db.UpsertNodeRoleParams{
		NodeID:   nodeID,
		UserID:   userID,
		RoleType: db.RoleType(role),
	})
	if err != nil {
		return workspace.NodeRole{}, MapError(err)
	}
	return r.enrichNodeRole(ctx, q, row)
}

func (r *WorkspaceRepository) DeleteNodeRole(ctx context.Context, nodeID, userID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).DeleteNodeRole(ctx, db.DeleteNodeRoleParams{
		NodeID: nodeID,
		UserID: userID,
	}))
}

func (r *WorkspaceRepository) GetUserStatus(ctx context.Context, userID int64) (workspace.UserStatus, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetUserByID(ctx, userID)
	if err != nil {
		return workspace.UserStatus{}, MapError(err)
	}
	return workspace.UserStatus{
		ID:         row.ID,
		Username:   row.Username,
		IsDisabled: row.IsDisabled,
	}, nil
}

func (r *WorkspaceRepository) GetProjectStorageBytes(ctx context.Context, projectID int64) (int64, error) {
	n, err := QueriesFromContext(ctx, r.pool).GetProjectStorageBytes(ctx, projectID)
	if err != nil {
		return 0, MapError(err)
	}
	return n, nil
}

func (r *WorkspaceRepository) CreateOwnershipTransfer(ctx context.Context, projectID, fromUserID, toUserID int64, expiresAt *time.Time) (workspace.OwnershipTransfer, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateOwnershipTransfer(ctx, db.CreateOwnershipTransferParams{
		ProjectID:  projectID,
		FromUserID: fromUserID,
		ToUserID:   toUserID,
		ExpiresAt:  idToPGTimestamptz(expiresAt),
	})
	if err != nil {
		return workspace.OwnershipTransfer{}, MapError(err)
	}
	return mapOwnershipTransfer(row), nil
}

func (r *WorkspaceRepository) GetOwnershipTransferByID(ctx context.Context, id int64) (workspace.OwnershipTransfer, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetOwnershipTransferByID(ctx, id)
	if err != nil {
		return workspace.OwnershipTransfer{}, MapError(err)
	}
	return mapOwnershipTransfer(row), nil
}

func (r *WorkspaceRepository) ListIncomingOwnershipTransfers(ctx context.Context, toUserID int64, status *workspace.TransferStatus) ([]workspace.OwnershipTransfer, error) {
	var st db.NullTransferStatus
	if status != nil {
		st = db.NullTransferStatus{
			TransferStatus: db.TransferStatus(*status),
			Valid:          true,
		}
	}
	rows, err := QueriesFromContext(ctx, r.pool).ListIncomingOwnershipTransfers(ctx, db.ListIncomingOwnershipTransfersParams{
		ToUserID: toUserID,
		Status:   st,
	})
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]workspace.OwnershipTransfer, 0, len(rows))
	for _, row := range rows {
		projectName := row.ProjectName
		fromUsername := row.FromUsername
		items = append(items, workspace.OwnershipTransfer{
			ID:           row.ID,
			ProjectID:    row.ProjectID,
			ProjectName:  &projectName,
			FromUserID:   row.FromUserID,
			FromUsername: &fromUsername,
			ToUserID:     row.ToUserID,
			Status:       workspace.TransferStatus(row.Status),
			CreatedAt:    row.CreatedAt.Time,
			ExpiresAt:    row.ExpiresAt.Time,
			ResolvedAt:   idFromPGTimestamptz(row.ResolvedAt),
		})
	}
	return items, nil
}

func (r *WorkspaceRepository) ResolveOwnershipTransfer(ctx context.Context, id int64, status workspace.TransferStatus) (workspace.OwnershipTransfer, error) {
	row, err := QueriesFromContext(ctx, r.pool).ResolveOwnershipTransfer(ctx, db.ResolveOwnershipTransferParams{
		Status: db.TransferStatus(status),
		ID:     id,
	})
	if err != nil {
		return workspace.OwnershipTransfer{}, MapError(err)
	}
	return mapOwnershipTransfer(row), nil
}

func (r *WorkspaceRepository) UpdateProjectOwner(ctx context.Context, projectID, newOwnerID int64) (workspace.Project, error) {
	row, err := QueriesFromContext(ctx, r.pool).UpdateProjectOwner(ctx, db.UpdateProjectOwnerParams{
		NewOwnerID: newOwnerID,
		ProjectID:  projectID,
	})
	if err != nil {
		return workspace.Project{}, MapError(err)
	}
	return mapProject(row), nil
}

func (r *WorkspaceRepository) TransferProjectExclusiveBlobs(ctx context.Context, projectID, newOwnerID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).TransferProjectExclusiveBlobs(ctx, db.TransferProjectExclusiveBlobsParams{
		NewOwnerID: newOwnerID,
		ProjectID:  projectID,
	}))
}

func (r *WorkspaceRepository) ListProjectSharedBlobs(ctx context.Context, projectID int64) ([]workspace.SharedBlobRef, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListProjectSharedBlobs(ctx, projectID)
	if err != nil {
		return nil, MapError(err)
	}
	items := make([]workspace.SharedBlobRef, 0, len(rows))
	for _, row := range rows {
		items = append(items, workspace.SharedBlobRef{
			SnapshotID: row.SnapshotID,
			BlobID:     row.BlobID,
			ObjectKey:  row.ObjectKey,
			Size:       row.Size,
			Hash:       idFromPGText(row.Hash),
		})
	}
	return items, nil
}

func (r *WorkspaceRepository) CreateBlob(ctx context.Context, input workspace.CreateBlobInput) (int64, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateBlob(ctx, db.CreateBlobParams{
		OwnerID:   input.OwnerID,
		ObjectKey: input.ObjectKey,
		Size:      input.Size,
		Hash:      idToPGText(input.Hash),
	})
	if err != nil {
		return 0, MapError(err)
	}
	return row.ID, nil
}

func (r *WorkspaceRepository) SwitchSnapshotBlob(ctx context.Context, snapshotID, newBlobID int64) error {
	_, err := QueriesFromContext(ctx, r.pool).SwitchSnapshotBlob(ctx, db.SwitchSnapshotBlobParams{
		NewBlobID:  newBlobID,
		SnapshotID: snapshotID,
	})
	return MapError(err)
}

func (r *WorkspaceRepository) enrichProjectMember(ctx context.Context, q *db.Queries, row db.ProjectMember) (workspace.ProjectMember, error) {
	user, err := q.GetUserByID(ctx, row.UserID)
	if err != nil {
		return workspace.ProjectMember{}, MapError(err)
	}
	return workspace.ProjectMember{
		ProjectID:  row.ProjectID,
		UserID:     row.UserID,
		Username:   user.Username,
		FirstName:  idFromPGText(user.FirstName),
		SecondName: idFromPGText(user.SecondName),
		RoleType:   shared.Role(row.RoleType),
		JoinedAt:   row.JoinedAt.Time,
	}, nil
}

func (r *WorkspaceRepository) enrichNodeRole(ctx context.Context, q *db.Queries, row db.RolesInNode) (workspace.NodeRole, error) {
	user, err := q.GetUserByID(ctx, row.UserID)
	if err != nil {
		return workspace.NodeRole{}, MapError(err)
	}
	return workspace.NodeRole{
		NodeID:     row.NodeID,
		UserID:     row.UserID,
		Username:   user.Username,
		FirstName:  idFromPGText(user.FirstName),
		SecondName: idFromPGText(user.SecondName),
		RoleType:   shared.Role(row.RoleType),
		JoinedAt:   row.JoinedAt.Time,
	}, nil
}

func mapProject(row db.Project) workspace.Project {
	return workspace.Project{
		ID:          row.ID,
		Name:        row.Name,
		Description: idFromPGText(row.Description),
		OwnerID:     row.OwnerID,
		CreatedAt:   row.CreatedAt.Time,
		ProjectType: workspace.ProjectType(row.ProjectType),
	}
}

func mapOwnershipTransfer(row db.OwnershipTransfer) workspace.OwnershipTransfer {
	return workspace.OwnershipTransfer{
		ID:         row.ID,
		ProjectID:  row.ProjectID,
		FromUserID: row.FromUserID,
		ToUserID:   row.ToUserID,
		Status:     workspace.TransferStatus(row.Status),
		CreatedAt:  row.CreatedAt.Time,
		ExpiresAt:  row.ExpiresAt.Time,
		ResolvedAt: idFromPGTimestamptz(row.ResolvedAt),
	}
}
