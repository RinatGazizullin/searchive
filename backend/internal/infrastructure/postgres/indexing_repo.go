package postgres

import (
	"context"
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/scheduler"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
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

const searchAccessibleFilesSmartQuery = `
WITH q AS (
    SELECT
        NULLIF(trim(COALESCE($2::TEXT, '')), '') AS raw_q,
        CASE
            WHEN NULLIF(trim(COALESCE($2::TEXT, '')), '') IS NULL THEN NULL::tsquery
            ELSE plainto_tsquery('russian', trim($2::TEXT)) || plainto_tsquery('english', trim($2::TEXT))
        END AS tsq
),
candidates AS (
    SELECT
        p.id                                     AS project_id,
        fn.id                                    AS file_id,
        fn.name                                  AS file_name,
        fn.file_kind                             AS file_kind,
        s.id                                     AS snapshot_id,
        s.version                                AS version,
        s.modified_at                            AS modified_at,
        fc.snippet_text                          AS snippet_text,
        COALESCE(fc.auto_tags, '{}'::TEXT[])     AS auto_tags,
        COALESCE(ut_agg.tags, '{}'::TEXT[])      AS user_tags,
        fc.taken_at                              AS taken_at,
        COALESCE(fc.search_vector, ''::tsvector) AS search_vector,
        concat_ws(
            ' ',
            fn.name,
            COALESCE(array_to_string(ut_agg.tags, ' '), ''),
            COALESCE(array_to_string(fc.auto_tags, ' '), ''),
            COALESCE(fc.camera_model, ''),
            COALESCE(fc.snippet_text, '')
        )                                        AS haystack,
        q.raw_q                                  AS raw_q,
        q.tsq                                    AS tsq
    FROM q
    CROSS JOIN snapshot s
    JOIN file_node fn ON fn.id = s.file_id
    JOIN project p    ON p.id = fn.project_id
    LEFT JOIN file_content fc ON fc.snapshot_id = s.id
    LEFT JOIN LATERAL (
        SELECT array_agg(ut.tag ORDER BY ut.tag) AS tags
        FROM user_tag ut
        WHERE ut.node_id = fn.id
    ) ut_agg ON TRUE
    WHERE fn.node_type = 'file'::node_type
      AND fn.trashed_at IS NULL
      AND NOT EXISTS (
          SELECT 1
          FROM snapshot s2
          WHERE s2.file_id = s.file_id
            AND s2.version > s.version
      )
      AND NOT EXISTS (
          WITH RECURSIVE anc AS (
              SELECT fn.parent AS id, 1 AS depth
              UNION ALL
              SELECT f2.parent, anc.depth + 1
              FROM file_node f2
              JOIN anc ON f2.id = anc.id
              WHERE f2.parent IS NOT NULL
                AND anc.depth < 100
          )
          SELECT 1
          FROM anc
          JOIN file_node f_anc ON f_anc.id = anc.id
          WHERE f_anc.trashed_at IS NOT NULL
      )
      AND (
          p.owner_id = $1::BIGINT
          OR p.project_type = 'public'::project_type
          OR EXISTS (
              SELECT 1
              FROM project_member pm
              WHERE pm.project_id = p.id
                AND pm.user_id = $1::BIGINT
          )
          OR EXISTS (
              WITH RECURSIVE node_anc AS (
                  SELECT fn.id AS id, fn.parent AS parent, 1 AS depth
                  UNION ALL
                  SELECT f2.id, f2.parent, node_anc.depth + 1
                  FROM file_node f2
                  JOIN node_anc ON f2.id = node_anc.parent
                  WHERE node_anc.parent IS NOT NULL
                    AND node_anc.depth < 100
              )
              SELECT 1
              FROM node_anc na
              JOIN roles_in_node rin ON rin.node_id = na.id
              WHERE rin.user_id = $1::BIGINT
          )
      )
      AND ($6::file_kind IS NULL OR fn.file_kind = $6::file_kind)
      AND ($7::TIMESTAMPTZ IS NULL OR fc.taken_at >= $7::TIMESTAMPTZ)
      AND ($8::TIMESTAMPTZ IS NULL OR fc.taken_at <= $8::TIMESTAMPTZ)
      AND (
          $9::TEXT[] IS NULL
          OR cardinality($9::TEXT[]) = 0
          OR (COALESCE(fc.auto_tags, '{}'::TEXT[]) || COALESCE(ut_agg.tags, '{}'::TEXT[])) @> $9::TEXT[]
      )
)
SELECT
    project_id,
    file_id,
    file_name,
    file_kind,
    snapshot_id,
    version,
    snippet_text,
    (
        CASE
            WHEN raw_q IS NULL THEN 0::REAL
            WHEN $3::BOOLEAN THEN (
                CASE WHEN file_name ~* $4::TEXT THEN 2.0 ELSE 0.0 END
                + CASE WHEN COALESCE(snippet_text, '') ~* $4::TEXT THEN 1.0 ELSE 0.5 END
                + CASE WHEN tsq IS NOT NULL THEN ts_rank(search_vector, tsq) ELSE 0.0 END
            )::REAL
            ELSE (
                CASE WHEN $4::TEXT IS NOT NULL AND haystack ~* $4::TEXT THEN 1.5 ELSE 0.0 END
                + CASE WHEN cardinality($5::TEXT[]) > 0 AND file_name ILIKE $5[1] ESCAPE '\' THEN 0.5 ELSE 0.0 END
                + CASE WHEN tsq IS NOT NULL THEN ts_rank(search_vector, tsq) ELSE 0.0 END
                + 0.1
            )::REAL
        END
    ) AS rank,
    auto_tags,
    user_tags,
    taken_at
FROM candidates
WHERE
    raw_q IS NULL
    OR (
        $3::BOOLEAN
        AND $4::TEXT IS NOT NULL
        AND haystack ~* $4::TEXT
    )
    OR (
        NOT $3::BOOLEAN
        AND (
            (tsq IS NOT NULL AND search_vector @@ tsq)
            OR (
                cardinality($5::TEXT[]) > 0
                AND NOT EXISTS (
                    SELECT 1
                    FROM unnest($5::TEXT[]) AS term
                    WHERE haystack NOT ILIKE term ESCAPE '\'
                )
            )
        )
    )
ORDER BY rank DESC, modified_at DESC
LIMIT $10::INT
`

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_'
}

func buildExactMatchRegex(raw string) pgtype.Text {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return pgtype.Text{}
	}
	fields := strings.Fields(trimmed)
	escapedParts := make([]string, 0, len(fields))
	for _, f := range fields {
		escapedParts = append(escapedParts, regexp.QuoteMeta(f))
	}
	body := strings.Join(escapedParts, "[[:space:]]+")

	firstRune, _ := utf8.DecodeRuneInString(trimmed)
	lastRune, _ := utf8.DecodeLastRuneInString(trimmed)

	var b strings.Builder
	if isWordRune(firstRune) {
		b.WriteString(`(^|[^[:alnum:]_])`)
	}
	b.WriteString(body)
	if isWordRune(lastRune) {
		b.WriteString(`([^[:alnum:]_]|$)`)
	}
	return pgtype.Text{String: b.String(), Valid: true}
}

func buildILikePatterns(raw string) []string {
	fields := strings.Fields(strings.TrimSpace(raw))
	if len(fields) == 0 {
		return []string{}
	}
	replacer := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		out = append(out, "%"+replacer.Replace(f)+"%")
	}
	return out
}

func (r *IndexingRepository) SearchAccessibleFiles(ctx context.Context, query domainindexing.SearchQuery) ([]domainindexing.SearchResult, error) {
	exec := ExecutorFromContext(ctx, r.pool)

	var queryText pgtype.Text
	if query.Query != "" {
		queryText = pgtype.Text{String: query.Query, Valid: true}
	}
	var fileKind pgtype.Text
	if query.FileKind != nil {
		fileKind = pgtype.Text{String: string(*query.FileKind), Valid: true}
	}
	var tags []string
	if len(query.Tags) > 0 {
		tags = query.Tags
	}

	exactRegex := buildExactMatchRegex(query.Query)
	ilikeTerms := buildILikePatterns(query.Query)

	rows, err := exec.Query(
		ctx,
		searchAccessibleFilesSmartQuery,
		query.UserID,
		queryText,
		query.Exact,
		exactRegex,
		ilikeTerms,
		fileKind,
		ptrToTimestamptz(query.TakenFrom),
		ptrToTimestamptz(query.TakenTo),
		tags,
		query.Limit,
	)
	if err != nil {
		return nil, MapError(err)
	}
	defer rows.Close()

	results := make([]domainindexing.SearchResult, 0)
	snapshotIDs := make([]int64, 0)
	for rows.Next() {
		var (
			projectID   int64
			fileID      int64
			fileName    string
			fkRaw       pgtype.Text
			snapshotID  int64
			version     int32
			snippetText pgtype.Text
			rank        float32
			autoTags    []string
			userTags    []string
			takenAt     pgtype.Timestamptz
		)
		if err := rows.Scan(
			&projectID,
			&fileID,
			&fileName,
			&fkRaw,
			&snapshotID,
			&version,
			&snippetText,
			&rank,
			&autoTags,
			&userTags,
			&takenAt,
		); err != nil {
			return nil, MapError(err)
		}
		var fk *domainindexing.FileKind
		if fkRaw.Valid {
			k := domainindexing.FileKind(fkRaw.String)
			fk = &k
		}
		if autoTags == nil {
			autoTags = []string{}
		}
		if userTags == nil {
			userTags = []string{}
		}
		results = append(results, domainindexing.SearchResult{
			ProjectID:   projectID,
			FileID:      fileID,
			FileName:    fileName,
			FileKind:    fk,
			SnapshotID:  snapshotID,
			Version:     version,
			SnippetText: textToPtr(snippetText),
			Rank:        rank,
			AutoTags:    autoTags,
			UserTags:    userTags,
			TakenAt:     timestamptzToPtr(takenAt),
		})
		snapshotIDs = append(snapshotIDs, snapshotID)
	}
	if err := rows.Err(); err != nil {
		return nil, MapError(err)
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
