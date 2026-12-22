package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

type StorageRepository struct {
	pool *pgxpool.Pool
}

var _ storage.Repository = (*StorageRepository)(nil)

func NewStorageRepository(pool *pgxpool.Pool) *StorageRepository {
	return &StorageRepository{pool: pool}
}

func (r *StorageRepository) GetProjectInfo(ctx context.Context, projectID int64) (storage.ProjectInfo, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetProjectByID(ctx, projectID)
	if err != nil {
		return storage.ProjectInfo{}, MapError(err)
	}
	return storage.ProjectInfo{
		ID:      row.ID,
		OwnerID: row.OwnerID,
		Name:    row.Name,
	}, nil
}

func (r *StorageRepository) CreateNode(ctx context.Context, params storage.CreateNodeParams) (storage.FileNode, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateFileNode(ctx, db.CreateFileNodeParams{
		ProjectID: params.ProjectID,
		Name:      params.Name,
		NodeType:  db.NodeType(params.NodeType),
		FileKind:  toNullFileKind(params.FileKind),
		MimeType:  toPGText(params.MimeType),
		CreatedBy: toPGInt8(params.CreatedBy),
		Parent:    toPGInt8(params.ParentID),
	})
	if err != nil {
		return storage.FileNode{}, MapError(err)
	}
	return mapFileNode(row), nil
}

func (r *StorageRepository) GetNodeByID(ctx context.Context, id int64) (storage.FileNode, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetFileNodeByID(ctx, id)
	if err != nil {
		return storage.FileNode{}, MapError(err)
	}
	return mapFileNode(row), nil
}

func (r *StorageRepository) ListFolderChildren(ctx context.Context, projectID int64, parentID *int64) ([]storage.FileNode, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListFolderChildren(ctx, db.ListFolderChildrenParams{
		ProjectID: projectID,
		Parent:    toPGInt8(parentID),
	})
	if err != nil {
		return nil, MapError(err)
	}
	nodes := make([]storage.FileNode, 0, len(rows))
	for _, row := range rows {
		nodes = append(nodes, mapFileNode(row))
	}
	return nodes, nil
}

func (r *StorageRepository) GetFilePath(ctx context.Context, nodeID int64) (string, error) {
	path, err := QueriesFromContext(ctx, r.pool).GetFilePath(ctx, nodeID)
	if err != nil {
		return "", MapError(err)
	}
	return path, nil
}

func (r *StorageRepository) HasTrashedAncestor(ctx context.Context, nodeID int64) (bool, error) {
	has, err := QueriesFromContext(ctx, r.pool).HasTrashedAncestor(ctx, nodeID)
	if err != nil {
		return false, MapError(err)
	}
	return has, nil
}

func (r *StorageRepository) RenameNode(ctx context.Context, id int64, name string) (storage.FileNode, error) {
	row, err := QueriesFromContext(ctx, r.pool).RenameFileNode(ctx, db.RenameFileNodeParams{
		Name: name,
		ID:   id,
	})
	if err != nil {
		return storage.FileNode{}, MapError(err)
	}
	return mapFileNode(row), nil
}

func (r *StorageRepository) MoveNode(ctx context.Context, id int64, parentID *int64) (storage.FileNode, error) {
	row, err := QueriesFromContext(ctx, r.pool).MoveFileNode(ctx, db.MoveFileNodeParams{
		Parent: toPGInt8(parentID),
		ID:     id,
	})
	if err != nil {
		return storage.FileNode{}, MapError(err)
	}
	return mapFileNode(row), nil
}

func (r *StorageRepository) TrashNode(ctx context.Context, id int64) (storage.FileNode, error) {
	row, err := QueriesFromContext(ctx, r.pool).TrashFileNode(ctx, id)
	if err != nil {
		return storage.FileNode{}, MapError(err)
	}
	return mapFileNode(row), nil
}

func (r *StorageRepository) ListTrashedNodes(ctx context.Context, projectID int64, page shared.Page) ([]storage.FileNode, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListTrashedNodes(ctx, db.ListTrashedNodesParams{
		ProjectID:   projectID,
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	nodes := make([]storage.FileNode, 0, len(rows))
	for _, row := range rows {
		nodes = append(nodes, mapFileNode(row))
	}
	return nodes, nil
}

func (r *StorageRepository) RestoreNode(ctx context.Context, id int64) (storage.FileNode, error) {
	row, err := QueriesFromContext(ctx, r.pool).RestoreFileNode(ctx, id)
	if err != nil {
		return storage.FileNode{}, MapError(err)
	}
	return mapFileNode(row), nil
}

func (r *StorageRepository) DeleteNode(ctx context.Context, id int64) error {
	if err := QueriesFromContext(ctx, r.pool).DeleteFileNode(ctx, id); err != nil {
		return MapError(err)
	}
	return nil
}

func (r *StorageRepository) ListNodeUserTags(ctx context.Context, nodeID int64) ([]storage.UserTag, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListNodeUserTags(ctx, nodeID)
	if err != nil {
		return nil, MapError(err)
	}
	tags := make([]storage.UserTag, 0, len(rows))
	for _, row := range rows {
		tags = append(tags, mapUserTag(row))
	}
	return tags, nil
}

func (r *StorageRepository) AddUserTag(ctx context.Context, nodeID int64, tag string, createdBy *int64) (storage.UserTag, error) {
	row, err := QueriesFromContext(ctx, r.pool).AddUserTag(ctx, db.AddUserTagParams{
		NodeID:    nodeID,
		Tag:       tag,
		CreatedBy: toPGInt8(createdBy),
	})
	if err != nil {
		return storage.UserTag{}, MapError(err)
	}
	return mapUserTag(row), nil
}

func (r *StorageRepository) RemoveUserTag(ctx context.Context, nodeID int64, tag string) error {
	if err := QueriesFromContext(ctx, r.pool).RemoveUserTag(ctx, db.RemoveUserTagParams{
		NodeID: nodeID,
		Tag:    tag,
	}); err != nil {
		return MapError(err)
	}
	return nil
}

func (r *StorageRepository) RebuildLatestSnapshotSearchVector(ctx context.Context, fileID int64) error {
	if err := QueriesFromContext(ctx, r.pool).RebuildLatestSnapshotSearchVector(ctx, db.RebuildLatestSnapshotSearchVectorParams{
		FullText: pgtype.Text{},
		FileID:   fileID,
	}); err != nil {
		return MapError(err)
	}
	return nil
}

func (r *StorageRepository) AcquireFileLock(ctx context.Context, fileID, userID int64, ttl time.Duration) (int64, error) {
	lockID, err := QueriesFromContext(ctx, r.pool).AcquireFileLock(ctx, db.AcquireFileLockParams{
		FileID: fileID,
		UserID: userID,
		Ttl: pgtype.Interval{
			Microseconds: ttl.Microseconds(),
			Valid:        true,
		},
	})
	if err != nil {
		return 0, MapError(err)
	}
	return lockID, nil
}

func (r *StorageRepository) GetActiveFileLock(ctx context.Context, fileID int64) (storage.FileLock, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetActiveFileLock(ctx, fileID)
	if err != nil {
		return storage.FileLock{}, MapError(err)
	}
	return storage.FileLock{
		ID:               row.ID,
		FileID:           row.FileID,
		LockedBy:         row.LockedBy,
		LockedByUsername: row.LockedByUsername,
		Status:           storage.LockStatus(row.Status),
		CreatedAt:        fromPGTimestamptz(row.CreatedAt),
		ExpiresAt:        fromPGTimestamptz(row.ExpiresAt),
	}, nil
}

func (r *StorageRepository) ReleaseFileLockByHolder(ctx context.Context, fileID, userID int64) (storage.FileLock, error) {
	row, err := QueriesFromContext(ctx, r.pool).ReleaseFileLockByHolder(ctx, db.ReleaseFileLockByHolderParams{
		FileID: fileID,
		UserID: userID,
	})
	if err != nil {
		return storage.FileLock{}, MapError(err)
	}
	return mapFileLock(row), nil
}

func (r *StorageRepository) ForceReleaseFileLock(ctx context.Context, fileID int64) (storage.FileLock, error) {
	row, err := QueriesFromContext(ctx, r.pool).ForceReleaseFileLock(ctx, fileID)
	if err != nil {
		return storage.FileLock{}, MapError(err)
	}
	return mapFileLock(row), nil
}

func (r *StorageRepository) CreateUploadTicket(ctx context.Context, params storage.CreateUploadTicketParams) (storage.UploadTicket, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateUploadTicket(ctx, db.CreateUploadTicketParams{
		ProjectID:    params.ProjectID,
		ParentID:     toPGInt8(params.ParentID),
		TargetFileID: toPGInt8(params.TargetFileID),
		UserID:       params.UserID,
		ExpiresAt:    toPGTimestamptz(params.ExpiresAt),
		ObjectKey:    params.ObjectKey,
		Size:         params.Size,
		FileName:     params.FileName,
	})
	if err != nil {
		return storage.UploadTicket{}, MapError(err)
	}
	return mapUploadTicket(row), nil
}

func (r *StorageRepository) GetUploadTicketByID(ctx context.Context, id int64) (storage.UploadTicket, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetUploadTicketByID(ctx, id)
	if err != nil {
		return storage.UploadTicket{}, MapError(err)
	}
	return mapUploadTicket(row), nil
}

func (r *StorageRepository) CompleteUploadTicket(ctx context.Context, id int64, targetFileID *int64) (storage.UploadTicket, error) {
	row, err := QueriesFromContext(ctx, r.pool).CompleteUploadTicket(ctx, db.CompleteUploadTicketParams{
		TargetFileID: toPGInt8(targetFileID),
		ID:           id,
	})
	if err != nil {
		return storage.UploadTicket{}, MapError(err)
	}
	return mapUploadTicket(row), nil
}

func (r *StorageRepository) FailUploadTicket(ctx context.Context, id int64) (storage.UploadTicket, error) {
	row, err := QueriesFromContext(ctx, r.pool).FailUploadTicket(ctx, id)
	if err != nil {
		return storage.UploadTicket{}, MapError(err)
	}
	return mapUploadTicket(row), nil
}

func (r *StorageRepository) CreateBlob(ctx context.Context, params storage.CreateBlobParams) (storage.Blob, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateBlob(ctx, db.CreateBlobParams{
		OwnerID:   params.OwnerID,
		ObjectKey: params.ObjectKey,
		Size:      params.Size,
		Hash:      toPGText(params.Hash),
	})
	if err != nil {
		return storage.Blob{}, MapError(err)
	}
	return storage.Blob{
		ID:        row.ID,
		OwnerID:   row.OwnerID,
		ObjectKey: row.ObjectKey,
		Size:      row.Size,
		Hash:      fromPGText(row.Hash),
		RefCount:  row.RefCount,
		CreatedAt: fromPGTimestamptz(row.CreatedAt),
	}, nil
}

func (r *StorageRepository) CreateSnapshot(ctx context.Context, params storage.CreateSnapshotParams) (storage.Snapshot, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateSnapshot(ctx, db.CreateSnapshotParams{
		FileID:            params.FileID,
		BlobID:            params.BlobID,
		Version:           toPGInt4(params.Version),
		PreviewObjectKey:  toPGText(params.PreviewObjectKey),
		FullTextObjectKey: toPGText(params.FullTextObjectKey),
		ModifiedBy:        toPGInt8(params.ModifiedBy),
	})
	if err != nil {
		return storage.Snapshot{}, MapError(err)
	}
	return storage.Snapshot{
		ID:                row.ID,
		FileID:            row.FileID,
		BlobID:            row.BlobID,
		Version:           row.Version,
		PreviewObjectKey:  fromPGText(row.PreviewObjectKey),
		FullTextObjectKey: fromPGText(row.FullTextObjectKey),
		ModifiedAt:        fromPGTimestamptz(row.ModifiedAt),
		ModifiedBy:        fromPGInt8(row.ModifiedBy),
	}, nil
}

func (r *StorageRepository) GetLatestSnapshotByFileID(ctx context.Context, fileID int64) (storage.Snapshot, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetLatestSnapshotByFileID(ctx, fileID)
	if err != nil {
		return storage.Snapshot{}, MapError(err)
	}
	return storage.Snapshot{
		ID:                row.ID,
		FileID:            row.FileID,
		BlobID:            row.BlobID,
		Version:           row.Version,
		Size:              row.BlobSize,
		Hash:              fromPGText(row.BlobHash),
		PreviewObjectKey:  fromPGText(row.PreviewObjectKey),
		FullTextObjectKey: fromPGText(row.FullTextObjectKey),
		BlobObjectKey:     row.BlobObjectKey,
		ModifiedAt:        fromPGTimestamptz(row.ModifiedAt),
		ModifiedBy:        fromPGInt8(row.ModifiedBy),
	}, nil
}

func (r *StorageRepository) GetSnapshotByID(ctx context.Context, id int64) (storage.Snapshot, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetSnapshotByID(ctx, id)
	if err != nil {
		return storage.Snapshot{}, MapError(err)
	}
	return storage.Snapshot{
		ID:                row.ID,
		FileID:            row.FileID,
		BlobID:            row.BlobID,
		Version:           row.Version,
		Size:              row.BlobSize,
		Hash:              fromPGText(row.BlobHash),
		PreviewObjectKey:  fromPGText(row.PreviewObjectKey),
		FullTextObjectKey: fromPGText(row.FullTextObjectKey),
		BlobObjectKey:     row.BlobObjectKey,
		ModifiedAt:        fromPGTimestamptz(row.ModifiedAt),
		ModifiedBy:        fromPGInt8(row.ModifiedBy),
	}, nil
}

func (r *StorageRepository) ListFileSnapshots(ctx context.Context, fileID int64) ([]storage.Snapshot, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListFileSnapshots(ctx, fileID)
	if err != nil {
		return nil, MapError(err)
	}
	snaps := make([]storage.Snapshot, 0, len(rows))
	for _, row := range rows {
		snaps = append(snaps, storage.Snapshot{
			ID:                 row.ID,
			FileID:             row.FileID,
			BlobID:             row.BlobID,
			Version:            row.Version,
			Size:               row.BlobSize,
			Hash:               fromPGText(row.BlobHash),
			PreviewObjectKey:   fromPGText(row.PreviewObjectKey),
			FullTextObjectKey:  fromPGText(row.FullTextObjectKey),
			BlobObjectKey:      row.BlobObjectKey,
			ModifiedAt:         fromPGTimestamptz(row.ModifiedAt),
			ModifiedBy:         fromPGInt8(row.ModifiedBy),
			ModifiedByUsername: fromPGText(row.ModifiedByUsername),
		})
	}
	return snaps, nil
}

func (r *StorageRepository) GetFileContentBySnapshotID(ctx context.Context, snapshotID int64) (storage.FileContent, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetFileContentBySnapshotID(ctx, snapshotID)
	if err != nil {
		return storage.FileContent{}, MapError(err)
	}
	autoTags := row.AutoTags
	if autoTags == nil {
		autoTags = make([]string, 0)
	}
	return storage.FileContent{
		SnapshotID:  row.SnapshotID,
		SnippetText: fromPGText(row.SnippetText),
		AutoTags:    autoTags,
		TakenAt:     fromPGNullTimestamptz(row.TakenAt),
		CameraModel: fromPGText(row.CameraModel),
		Latitude:    fromPGFloat8(row.Latitude),
		Longitude:   fromPGFloat8(row.Longitude),
		CreatedAt:   fromPGTimestamptz(row.CreatedAt),
	}, nil
}

func (r *StorageRepository) GetLatestProcessingJobStatus(ctx context.Context, snapshotID int64) (storage.JobStatus, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetLatestProcessingJobBySnapshot(ctx, snapshotID)
	if err != nil {
		return "", MapError(err)
	}
	return storage.JobStatus(row.Status), nil
}

func mapFileNode(row db.FileNode) storage.FileNode {
	return storage.FileNode{
		ID:        row.ID,
		ProjectID: row.ProjectID,
		Name:      row.Name,
		NodeType:  storage.NodeType(row.NodeType),
		FileKind:  fromNullFileKind(row.FileKind),
		MimeType:  fromPGText(row.MimeType),
		CreatedBy: fromPGInt8(row.CreatedBy),
		CreatedAt: fromPGTimestamptz(row.CreatedAt),
		UpdatedAt: fromPGTimestamptz(row.UpdatedAt),
		TrashedAt: fromPGNullTimestamptz(row.TrashedAt),
		ParentID:  fromPGInt8(row.Parent),
	}
}

func mapUserTag(row db.UserTag) storage.UserTag {
	return storage.UserTag{
		NodeID:    row.NodeID,
		Tag:       row.Tag,
		CreatedBy: fromPGInt8(row.CreatedBy),
		CreatedAt: fromPGTimestamptz(row.CreatedAt),
	}
}

func mapFileLock(row db.FileLock) storage.FileLock {
	return storage.FileLock{
		ID:        row.ID,
		FileID:    row.FileID,
		LockedBy:  row.LockedBy,
		Status:    storage.LockStatus(row.Status),
		CreatedAt: fromPGTimestamptz(row.CreatedAt),
		ExpiresAt: fromPGTimestamptz(row.ExpiresAt),
	}
}

func mapUploadTicket(row db.Ticket) storage.UploadTicket {
	return storage.UploadTicket{
		ID:           row.ID,
		ProjectID:    row.ProjectID,
		ParentID:     fromPGInt8(row.ParentID),
		TargetFileID: fromPGInt8(row.TargetFileID),
		UserID:       row.UserID,
		CreatedAt:    fromPGTimestamptz(row.CreatedAt),
		ExpiresAt:    fromPGTimestamptz(row.ExpiresAt),
		Status:       storage.UploadStatus(row.Status),
		ObjectKey:    row.ObjectKey,
		Size:         row.Size,
		FileName:     row.FileName,
		CompletedAt:  fromPGNullTimestamptz(row.CompletedAt),
	}
}

func toPGInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func fromPGInt8(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	val := v.Int64
	return &val
}

func toPGInt4(v *int32) pgtype.Int4 {
	if v == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *v, Valid: true}
}

func toPGText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func fromPGText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	val := v.String
	return &val
}

func toPGTimestamptz(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func fromPGTimestamptz(v pgtype.Timestamptz) time.Time {
	if !v.Valid {
		return time.Time{}
	}
	return v.Time
}

func fromPGNullTimestamptz(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func fromPGFloat8(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	val := v.Float64
	return &val
}

func toNullFileKind(k *storage.FileKind) db.NullFileKind {
	if k == nil {
		return db.NullFileKind{}
	}
	return db.NullFileKind{FileKind: db.FileKind(*k), Valid: true}
}

func fromNullFileKind(k db.NullFileKind) *storage.FileKind {
	if !k.Valid {
		return nil
	}
	val := storage.FileKind(k.FileKind)
	return &val
}
