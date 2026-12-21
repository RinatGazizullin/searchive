package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domainindexing "github.com/ProtosKey/searchive/backend/internal/domain/indexing"
	"github.com/ProtosKey/searchive/backend/internal/infrastructure/scheduler"
	db "github.com/ProtosKey/searchive/backend/internal/repository/sqlc"
)

type IndexingRepository struct {
	pool *pgxpool.Pool
}

var (
	_ domainindexing.Repository       = (*IndexingRepository)(nil)
	_ scheduler.MaintenanceRepository = (*IndexingRepository)(nil)
)

func NewIndexingRepository(pool *pgxpool.Pool) *IndexingRepository {
	return &IndexingRepository{pool: pool}
}

func (r *IndexingRepository) AcquireNextProcessingJob(ctx context.Context, leaseTTL time.Duration) (domainindexing.AcquiredJob, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.AcquireNextProcessingJob(ctx, pgtype.Interval{
		Microseconds: leaseTTL.Microseconds(),
		Valid:        true,
	})
	if err != nil {
		return domainindexing.AcquiredJob{}, MapError(err)
	}
	return domainindexing.AcquiredJob{
		JobID:      row.JobID,
		JobType:    domainindexing.JobType(row.JobType),
		SnapshotID: int8ToPtr(row.SnapshotID),
		BlobID:     int8ToPtr(row.BlobID),
		ObjectKey:  row.ObjectKey,
		FileID:     int8ToPtr(row.FileID),
	}, nil
}

func (r *IndexingRepository) GetProcessingJobByID(ctx context.Context, id int64) (domainindexing.ProcessingJob, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetProcessingJobByID(ctx, id)
	if err != nil {
		return domainindexing.ProcessingJob{}, MapError(err)
	}
	return mapProcessingJob(row), nil
}

func (r *IndexingRepository) CompleteProcessingJob(ctx context.Context, id int64) (domainindexing.ProcessingJob, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.CompleteProcessingJob(ctx, id)
	if err != nil {
		return domainindexing.ProcessingJob{}, MapError(err)
	}
	return mapProcessingJob(row), nil
}

func (r *IndexingRepository) FailProcessingJob(ctx context.Context, id int64, errorMessage string) (domainindexing.JobStatus, error) {
	q := QueriesFromContext(ctx, r.pool)
	status, err := q.FailProcessingJob(ctx, db.FailProcessingJobParams{
		JobID:        id,
		ErrorMessage: errorMessage,
	})
	if err != nil {
		return "", MapError(err)
	}
	return domainindexing.JobStatus(status), nil
}

func (r *IndexingRepository) ListProcessingJobs(ctx context.Context, filter domainindexing.JobFilter) ([]domainindexing.ProcessingJob, error) {
	q := QueriesFromContext(ctx, r.pool)
	var status db.NullJobStatus
	if filter.Status != nil {
		status = db.NullJobStatus{JobStatus: db.JobStatus(*filter.Status), Valid: true}
	}
	var jobType db.NullJobType
	if filter.JobType != nil {
		jobType = db.NullJobType{JobType: db.JobType(*filter.JobType), Valid: true}
	}
	rows, err := q.ListProcessingJobs(ctx, db.ListProcessingJobsParams{
		Status:      status,
		JobType:     jobType,
		OffsetCount: filter.Offset,
		LimitCount:  filter.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}
	out := make([]domainindexing.ProcessingJob, 0, len(rows))
	for _, row := range rows {
		out = append(out, mapProcessingJob(row))
	}
	return out, nil
}

func (r *IndexingRepository) RetryProcessingJob(ctx context.Context, id int64) (domainindexing.ProcessingJob, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.RetryProcessingJob(ctx, id)
	if err != nil {
		return domainindexing.ProcessingJob{}, MapError(err)
	}
	return mapProcessingJob(row), nil
}

func (r *IndexingRepository) GetFileNodeInfo(ctx context.Context, fileID int64) (domainindexing.FileNodeInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	node, err := q.GetFileNodeByID(ctx, fileID)
	if err != nil {
		return domainindexing.FileNodeInfo{}, MapError(err)
	}
	var fk *domainindexing.FileKind
	if node.FileKind.Valid {
		k := domainindexing.FileKind(node.FileKind.FileKind)
		fk = &k
	}
	return domainindexing.FileNodeInfo{
		ID:        node.ID,
		ProjectID: node.ProjectID,
		Name:      node.Name,
		IsFile:    node.NodeType == db.NodeTypeFile,
		FileKind:  fk,
		MimeType:  textToPtr(node.MimeType),
		TrashedAt: timestamptzToPtr(node.TrashedAt),
	}, nil
}

func (r *IndexingRepository) GetSnapshotInfo(ctx context.Context, snapshotID int64) (domainindexing.SnapshotInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	snap, err := q.GetSnapshotByID(ctx, snapshotID)
	if err != nil {
		return domainindexing.SnapshotInfo{}, MapError(err)
	}
	node, err := q.GetFileNodeByID(ctx, snap.FileID)
	if err != nil {
		return domainindexing.SnapshotInfo{}, MapError(err)
	}
	kind := domainindexing.FileKindOther
	if node.FileKind.Valid {
		kind = domainindexing.FileKind(node.FileKind.FileKind)
	}
	return domainindexing.SnapshotInfo{
		SnapshotID:        snap.ID,
		FileID:            snap.FileID,
		ProjectID:         node.ProjectID,
		FileName:          node.Name,
		FileKind:          kind,
		MimeType:          textToPtr(node.MimeType),
		BlobID:            snap.BlobID,
		BlobOwnerID:       snap.BlobOwnerID,
		BlobObjectKey:     snap.BlobObjectKey,
		BlobSize:          snap.BlobSize,
		BlobHash:          textToPtr(snap.BlobHash),
		Version:           snap.Version,
		PreviewObjectKey:  textToPtr(snap.PreviewObjectKey),
		FullTextObjectKey: textToPtr(snap.FullTextObjectKey),
		ModifiedBy:        int8ToPtr(snap.ModifiedBy),
		ModifiedAt:        snap.ModifiedAt.Time,
	}, nil
}

func (r *IndexingRepository) GetLatestSnapshotByFileID(ctx context.Context, fileID int64) (domainindexing.SnapshotInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	snap, err := q.GetLatestSnapshotByFileID(ctx, fileID)
	if err != nil {
		return domainindexing.SnapshotInfo{}, MapError(err)
	}
	node, err := q.GetFileNodeByID(ctx, snap.FileID)
	if err != nil {
		return domainindexing.SnapshotInfo{}, MapError(err)
	}
	kind := domainindexing.FileKindOther
	if node.FileKind.Valid {
		kind = domainindexing.FileKind(node.FileKind.FileKind)
	}
	return domainindexing.SnapshotInfo{
		SnapshotID:        snap.ID,
		FileID:            snap.FileID,
		ProjectID:         node.ProjectID,
		FileName:          node.Name,
		FileKind:          kind,
		MimeType:          textToPtr(node.MimeType),
		BlobID:            snap.BlobID,
		BlobObjectKey:     snap.BlobObjectKey,
		BlobSize:          snap.BlobSize,
		BlobHash:          textToPtr(snap.BlobHash),
		Version:           snap.Version,
		PreviewObjectKey:  textToPtr(snap.PreviewObjectKey),
		FullTextObjectKey: textToPtr(snap.FullTextObjectKey),
		ModifiedBy:        int8ToPtr(snap.ModifiedBy),
		ModifiedAt:        snap.ModifiedAt.Time,
	}, nil
}

func (r *IndexingRepository) UpdateSnapshotArtifacts(ctx context.Context, snapshotID int64, previewKey, fullTextKey *string) error {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.UpdateSnapshotArtifacts(ctx, db.UpdateSnapshotArtifactsParams{
		PreviewObjectKey:  ptrToText(previewKey),
		FullTextObjectKey: ptrToText(fullTextKey),
		ID:                snapshotID,
	})
	return MapError(err)
}

func (r *IndexingRepository) UpdateBlobHashAndSize(ctx context.Context, blobID int64, hash string, size int64) (domainindexing.BlobInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.UpdateBlobHashAndSize(ctx, db.UpdateBlobHashAndSizeParams{
		Hash: hash,
		Size: size,
		ID:   blobID,
	})
	if err != nil {
		return domainindexing.BlobInfo{}, MapError(err)
	}
	return mapBlobInfo(row), nil
}

func (r *IndexingRepository) FindDuplicateBlobByOwnerAndHash(
	ctx context.Context,
	ownerID int64,
	hash string,
	size int64,
	excludeBlobID int64,
) (domainindexing.BlobInfo, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.FindDuplicateBlobByOwnerAndHash(ctx, db.FindDuplicateBlobByOwnerAndHashParams{
		OwnerID:       ownerID,
		Hash:          hash,
		Size:          size,
		ExcludeBlobID: excludeBlobID,
	})
	if err != nil {
		return domainindexing.BlobInfo{}, MapError(err)
	}
	return mapBlobInfo(row), nil
}

func (r *IndexingRepository) SwitchSnapshotBlob(ctx context.Context, snapshotID, newBlobID int64) error {
	q := QueriesFromContext(ctx, r.pool)
	_, err := q.SwitchSnapshotBlob(ctx, db.SwitchSnapshotBlobParams{
		NewBlobID:  newBlobID,
		SnapshotID: snapshotID,
	})
	return MapError(err)
}

func (r *IndexingRepository) DeleteBlobByID(ctx context.Context, blobID int64) error {
	q := QueriesFromContext(ctx, r.pool)
	return MapError(q.DeleteBlobByID(ctx, blobID))
}

func (r *IndexingRepository) GetFileContentBySnapshotID(ctx context.Context, snapshotID int64) (domainindexing.FileContent, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.GetFileContentBySnapshotID(ctx, snapshotID)
	if err != nil {
		return domainindexing.FileContent{}, MapError(err)
	}
	tags := row.AutoTags
	if tags == nil {
		tags = []string{}
	}
	return domainindexing.FileContent{
		ID:          row.ID,
		SnapshotID:  row.SnapshotID,
		SnippetText: textToPtr(row.SnippetText),
		AutoTags:    tags,
		TakenAt:     timestamptzToPtr(row.TakenAt),
		CameraModel: textToPtr(row.CameraModel),
		Latitude:    float8ToPtr(row.Latitude),
		Longitude:   float8ToPtr(row.Longitude),
		CreatedAt:   row.CreatedAt.Time,
	}, nil
}

func (r *IndexingRepository) UpsertFileContent(ctx context.Context, params domainindexing.UpsertFileContentParams) (domainindexing.FileContent, error) {
	q := QueriesFromContext(ctx, r.pool)
	autoTags := params.AutoTags
	if autoTags == nil {
		autoTags = []string{}
	}
	row, err := q.UpsertFileContent(ctx, db.UpsertFileContentParams{
		SnapshotID:  params.SnapshotID,
		SnippetText: ptrToText(params.SnippetText),
		AutoTags:    autoTags,
		TakenAt:     ptrToTimestamptz(params.TakenAt),
		CameraModel: ptrToText(params.CameraModel),
		Latitude:    ptrToFloat8(params.Latitude),
		Longitude:   ptrToFloat8(params.Longitude),
		FullText:    ptrToText(params.FullText),
	})
	if err != nil {
		return domainindexing.FileContent{}, MapError(err)
	}
	tags := row.AutoTags
	if tags == nil {
		tags = []string{}
	}
	return domainindexing.FileContent{
		ID:          row.ID,
		SnapshotID:  row.SnapshotID,
		SnippetText: textToPtr(row.SnippetText),
		AutoTags:    tags,
		TakenAt:     timestamptzToPtr(row.TakenAt),
		CameraModel: textToPtr(row.CameraModel),
		Latitude:    float8ToPtr(row.Latitude),
		Longitude:   float8ToPtr(row.Longitude),
		CreatedAt:   row.CreatedAt.Time,
	}, nil
}

func (r *IndexingRepository) SearchAccessibleFiles(ctx context.Context, query domainindexing.SearchQuery) ([]domainindexing.SearchResult, error) {
	q := QueriesFromContext(ctx, r.pool)

	var queryText pgtype.Text
	if query.Query != "" {
		queryText = pgtype.Text{String: query.Query, Valid: true}
	}
	var fileKind db.NullFileKind
	if query.FileKind != nil {
		fileKind = db.NullFileKind{FileKind: db.FileKind(*query.FileKind), Valid: true}
	}
	var tags []string
	if len(query.Tags) > 0 {
		tags = query.Tags
	}

	rows, err := q.SearchAccessibleFiles(ctx, db.SearchAccessibleFilesParams{
		UserID:     query.UserID,
		Query:      queryText,
		FileKind:   fileKind,
		TakenFrom:  ptrToTimestamptz(query.TakenFrom),
		TakenTo:    ptrToTimestamptz(query.TakenTo),
		Tags:       tags,
		LimitCount: query.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}

	results := make([]domainindexing.SearchResult, 0, len(rows))
	snapshotIDs := make([]int64, 0, len(rows))
	for _, row := range rows {
		var fk *domainindexing.FileKind
		if row.FileKind.Valid {
			k := domainindexing.FileKind(row.FileKind.FileKind)
			fk = &k
		}
		autoTags := row.AutoTags
		if autoTags == nil {
			autoTags = []string{}
		}
		userTags := row.UserTags
		if userTags == nil {
			userTags = []string{}
		}
		results = append(results, domainindexing.SearchResult{
			ProjectID:   row.ProjectID,
			FileID:      row.FileID,
			FileName:    row.FileName,
			FileKind:    fk,
			SnapshotID:  row.SnapshotID,
			Version:     row.Version,
			SnippetText: textToPtr(row.SnippetText),
			Rank:        row.Rank,
			AutoTags:    autoTags,
			UserTags:    userTags,
			TakenAt:     timestamptzToPtr(row.TakenAt),
		})
		snapshotIDs = append(snapshotIDs, row.SnapshotID)
	}

	if len(snapshotIDs) > 0 {
		previewKeys, err := r.loadSnapshotPreviewKeys(ctx, snapshotIDs)
		if err != nil {
			return nil, MapError(err)
		}
		for i := range results {
			if key, ok := previewKeys[results[i].SnapshotID]; ok {
				k := key
				results[i].PreviewObjectKey = &k
			}
		}
	}

	return results, nil
}

func (r *IndexingRepository) loadSnapshotPreviewKeys(ctx context.Context, snapshotIDs []int64) (map[int64]string, error) {
	exec := ExecutorFromContext(ctx, r.pool)
	rows, err := exec.Query(
		ctx,
		"SELECT id, preview_object_key FROM snapshot WHERE id = ANY($1) AND preview_object_key IS NOT NULL",
		snapshotIDs,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	keys := make(map[int64]string, len(snapshotIDs))
	for rows.Next() {
		var id int64
		var key string
		if err := rows.Scan(&id, &key); err != nil {
			return nil, err
		}
		keys[id] = key
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return keys, nil
}

func (r *IndexingRepository) ExpireStaleRecords(ctx context.Context) (scheduler.ExpireStats, error) {
	q := QueriesFromContext(ctx, r.pool)
	row, err := q.ExpireStaleRecords(ctx)
	if err != nil {
		return scheduler.ExpireStats{}, MapError(err)
	}
	return scheduler.ExpireStats{
		ExpiredLocks:       row.ExpiredLocks,
		ExpiredTickets:     row.ExpiredTickets,
		ExpiredInvitations: row.ExpiredInvitations,
		ExpiredTransfers:   row.ExpiredTransfers,
		ReclaimedJobs:      row.ReclaimedJobs,
	}, nil
}

func (r *IndexingRepository) PurgeExpiredTrashedNodes(ctx context.Context, before time.Time) ([]scheduler.PurgedNode, error) {
	q := QueriesFromContext(ctx, r.pool)
	rows, err := q.PurgeExpiredTrashedNodes(ctx, pgtype.Timestamptz{
		Time:  before,
		Valid: true,
	})
	if err != nil {
		return nil, MapError(err)
	}
	out := make([]scheduler.PurgedNode, 0, len(rows))
	for _, row := range rows {
		out = append(out, scheduler.PurgedNode{
			ID:        row.ID,
			ProjectID: row.ProjectID,
			Name:      row.Name,
		})
	}
	return out, nil
}

func mapProcessingJob(row db.ProcessingJob) domainindexing.ProcessingJob {
	return domainindexing.ProcessingJob{
		ID:              row.ID,
		JobType:         domainindexing.JobType(row.JobType),
		SnapshotID:      int8ToPtr(row.SnapshotID),
		BlobID:          int8ToPtr(row.BlobID),
		TargetObjectKey: textToPtr(row.TargetObjectKey),
		Status:          domainindexing.JobStatus(row.Status),
		Attempts:        row.Attempts,
		MaxAttempts:     row.MaxAttempts,
		NextRetryAt:     row.NextRetryAt.Time,
		AcquiredAt:      timestamptzToPtr(row.AcquiredAt),
		LeaseExpiresAt:  timestamptzToPtr(row.LeaseExpiresAt),
		ErrorMessage:    textToPtr(row.ErrorMessage),
		CreatedAt:       row.CreatedAt.Time,
	}
}

func mapBlobInfo(row db.Blob) domainindexing.BlobInfo {
	return domainindexing.BlobInfo{
		ID:        row.ID,
		OwnerID:   row.OwnerID,
		ObjectKey: row.ObjectKey,
		Size:      row.Size,
		Hash:      textToPtr(row.Hash),
		RefCount:  row.RefCount,
		CreatedAt: row.CreatedAt.Time,
	}
}

func int8ToPtr(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	out := v.Int64
	return &out
}

func textToPtr(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	out := v.String
	return &out
}

func ptrToText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func timestamptzToPtr(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	out := v.Time
	return &out
}

func ptrToTimestamptz(v *time.Time) pgtype.Timestamptz {
	if v == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *v, Valid: true}
}

func float8ToPtr(v pgtype.Float8) *float64 {
	if !v.Valid {
		return nil
	}
	out := v.Float64
	return &out
}

func ptrToFloat8(v *float64) pgtype.Float8 {
	if v == nil {
		return pgtype.Float8{}
	}
	return pgtype.Float8{Float64: *v, Valid: true}
}
