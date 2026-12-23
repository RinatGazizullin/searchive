package indexing

import (
	"context"
	"encoding/json"
	"log/slog"
	"strings"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultSearchLimit = 50
	maxSearchLimit     = 200
	defaultPreviewTTL  = 15 * time.Minute
)

type SearchInput struct {
	Query     string
	Exact     bool
	FileKind  *domainindexing.FileKind
	TakenFrom *time.Time
	TakenTo   *time.Time
	Tags      []string
	Limit     int32
}

type SearchService struct {
	repo       domainindexing.Repository
	txManager  application.TxManager
	access     application.AccessChecker
	signer     application.ObjectSigner
	activity   application.ActivityRecorder
	logger     *slog.Logger
	previewTTL time.Duration
}

func NewSearchService(
	repo domainindexing.Repository,
	txManager application.TxManager,
	access application.AccessChecker,
	signer application.ObjectSigner,
	activity application.ActivityRecorder,
	logger *slog.Logger,
) *SearchService {
	if logger == nil {
		logger = slog.Default()
	}
	return &SearchService{
		repo:       repo,
		txManager:  txManager,
		access:     access,
		signer:     signer,
		activity:   activity,
		logger:     logger,
		previewTTL: defaultPreviewTTL,
	}
}

func (s *SearchService) SearchFiles(ctx context.Context, actor shared.Actor, input SearchInput) ([]domainindexing.SearchResult, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}

	if input.FileKind != nil && !input.FileKind.Valid() {
		return nil, &shared.ValidationError{Field: "file_kind", Message: "invalid file_kind"}
	}
	if input.TakenFrom != nil && input.TakenTo != nil && input.TakenFrom.After(*input.TakenTo) {
		return nil, &shared.ValidationError{Field: "taken_from", Message: "taken_from must not be after taken_to"}
	}

	limit := (shared.Page{Limit: input.Limit}).Normalize(defaultSearchLimit, maxSearchLimit).Limit
	normalizedTags := domainindexing.NormalizeTags(input.Tags)
	trimmedQuery := strings.TrimSpace(input.Query)

	results, err := s.repo.SearchAccessibleFiles(ctx, domainindexing.SearchQuery{
		UserID:    actor.UserID,
		Query:     trimmedQuery,
		Exact:     input.Exact,
		FileKind:  input.FileKind,
		TakenFrom: input.TakenFrom,
		TakenTo:   input.TakenTo,
		Tags:      normalizedTags,
		Limit:     limit,
	})
	if err != nil {
		return nil, err
	}

	for i := range results {
		if results[i].AutoTags == nil {
			results[i].AutoTags = []string{}
		}
		if results[i].UserTags == nil {
			results[i].UserTags = []string{}
		}
		if trimmedQuery != "" && results[i].SnippetText != nil {
			results[i].SnippetHasMatch = domainindexing.SnippetContainsQueryMatch(*results[i].SnippetText, trimmedQuery)
		}
		if s.signer != nil && results[i].PreviewObjectKey != nil && *results[i].PreviewObjectKey != "" {
			presigned, signErr := s.signer.PresignDownload(ctx, *results[i].PreviewObjectKey, s.previewTTL)
			if signErr != nil {
				s.logger.WarnContext(ctx, "failed to presign preview url for search result",
					slog.Int64("snapshot_id", results[i].SnapshotID),
					slog.String("error", signErr.Error()),
				)
				continue
			}
			url := presigned.URL
			results[i].PreviewURL = &url
		}
	}

	return results, nil
}

func (s *SearchService) DeleteAutoTag(ctx context.Context, actor shared.Actor, fileID int64, tag string) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	if fileID <= 0 {
		return &shared.ValidationError{Field: "file_id", Message: "must be a positive integer"}
	}
	trimmedTag := strings.TrimSpace(tag)
	if trimmedTag == "" {
		return &shared.ValidationError{Field: "tag", Message: "must not be empty"}
	}

	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleRedactor); err != nil {
		return err
	}

	return s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		node, err := s.repo.GetFileNodeInfo(txCtx, fileID)
		if err != nil {
			return err
		}
		if !node.IsFile {
			return &shared.ValidationError{Field: "file_id", Message: "node is not a file"}
		}
		if node.TrashedAt != nil {
			return shared.ErrFileTrashed
		}

		snap, err := s.repo.GetLatestSnapshotByFileID(txCtx, fileID)
		if err != nil {
			return err
		}

		content, err := s.repo.GetFileContentBySnapshotID(txCtx, snap.SnapshotID)
		if err != nil {
			return err
		}

		updatedTags := make([]string, 0, len(content.AutoTags))
		found := false
		for _, existing := range content.AutoTags {
			if existing == trimmedTag {
				found = true
				continue
			}
			updatedTags = append(updatedTags, existing)
		}
		if !found {
			return shared.ErrNotFound
		}

		if _, err := s.repo.UpsertFileContent(txCtx, domainindexing.UpsertFileContentParams{
			SnapshotID:  snap.SnapshotID,
			SnippetText: content.SnippetText,
			AutoTags:    updatedTags,
			TakenAt:     content.TakenAt,
			CameraModel: content.CameraModel,
			Latitude:    content.Latitude,
			Longitude:   content.Longitude,
			FullText:    content.SnippetText,
		}); err != nil {
			return err
		}

		if s.activity != nil {
			projectID := node.ProjectID
			userID := actor.UserID
			details, marshalErr := json.Marshal(map[string]any{
				"snapshot_id": snap.SnapshotID,
				"tag":         trimmedTag,
			})
			if marshalErr != nil {
				return marshalErr
			}
			if err := s.activity.Record(txCtx, application.ActivityEvent{
				ProjectID: &projectID,
				FileID:    &fileID,
				UserID:    &userID,
				Action:    "file.auto_tag_removed",
				Details:   details,
			}); err != nil {
				return err
			}
		}

		return nil
	})
}
