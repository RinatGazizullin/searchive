package http

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type SearchService interface {
	SearchFiles(ctx context.Context, actor shared.Actor, input appindexing.SearchInput) ([]domainindexing.SearchResult, error)
	DeleteAutoTag(ctx context.Context, actor shared.Actor, fileID int64, tag string) error
}

type SearchHandler struct {
	service SearchService
}

func NewSearchHandler(service SearchService) *SearchHandler {
	return &SearchHandler{service: service}
}

func (h *SearchHandler) RegisterRoutes(r chi.Router) {
	r.Get("/api/search", h.SearchFiles)
	r.Delete("/api/files/{fileId}/auto-tags/{tag}", h.DeleteAutoTag)
}

type searchResultDTO struct {
	ProjectID   int64      `json:"project_id"`
	FileID      int64      `json:"file_id"`
	FileName    string     `json:"file_name"`
	FileKind    *string    `json:"file_kind"`
	SnapshotID  int64      `json:"snapshot_id"`
	Version     int32      `json:"version"`
	SnippetText *string    `json:"snippet_text"`
	PreviewURL  *string    `json:"preview_url"`
	Rank        float32    `json:"rank"`
	AutoTags    []string   `json:"auto_tags"`
	UserTags    []string   `json:"user_tags"`
	TakenAt     *time.Time `json:"taken_at"`
}

func (h *SearchHandler) SearchFiles(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	var fileKind *domainindexing.FileKind
	if raw := strings.TrimSpace(query.Get("file_kind")); raw != "" {
		k := domainindexing.FileKind(raw)
		fileKind = &k
	}

	var takenFrom *time.Time
	if raw := strings.TrimSpace(query.Get("taken_from")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			WriteError(w, &shared.ValidationError{Field: "taken_from", Message: "invalid RFC3339 timestamp"})
			return
		}
		takenFrom = &parsed
	}

	var takenTo *time.Time
	if raw := strings.TrimSpace(query.Get("taken_to")); raw != "" {
		parsed, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			WriteError(w, &shared.ValidationError{Field: "taken_to", Message: "invalid RFC3339 timestamp"})
			return
		}
		takenTo = &parsed
	}

	var limit int32
	if raw := strings.TrimSpace(query.Get("limit")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 32)
		if err != nil || v <= 0 {
			WriteError(w, &shared.ValidationError{Field: "limit", Message: "must be a positive integer"})
			return
		}
		limit = int32(v)
	}

	var tags []string
	for _, rawGroup := range query["tags"] {
		for _, part := range strings.Split(rawGroup, ",") {
			if trimmed := strings.TrimSpace(part); trimmed != "" {
				tags = append(tags, trimmed)
			}
		}
	}

	exact := false
	if rawExact := strings.TrimSpace(query.Get("exact")); rawExact != "" {
		parsed, err := strconv.ParseBool(rawExact)
		if err != nil {
			WriteError(w, &shared.ValidationError{Field: "exact", Message: "must be a boolean"})
			return
		}
		exact = parsed
	}

	actor := shared.ActorFromContext(r.Context())
	results, err := h.service.SearchFiles(r.Context(), actor, appindexing.SearchInput{
		Query:     query.Get("q"),
		Exact:     exact,
		FileKind:  fileKind,
		TakenFrom: takenFrom,
		TakenTo:   takenTo,
		Tags:      tags,
		Limit:     limit,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	resp := make([]searchResultDTO, 0, len(results))
	for _, item := range results {
		var kindStr *string
		if item.FileKind != nil {
			s := string(*item.FileKind)
			kindStr = &s
		}
		autoTags := item.AutoTags
		if autoTags == nil {
			autoTags = []string{}
		}
		userTags := item.UserTags
		if userTags == nil {
			userTags = []string{}
		}
		resp = append(resp, searchResultDTO{
			ProjectID:   item.ProjectID,
			FileID:      item.FileID,
			FileName:    item.FileName,
			FileKind:    kindStr,
			SnapshotID:  item.SnapshotID,
			Version:     item.Version,
			SnippetText: item.SnippetText,
			PreviewURL:  item.PreviewURL,
			Rank:        item.Rank,
			AutoTags:    autoTags,
			UserTags:    userTags,
			TakenAt:     item.TakenAt,
		})
	}

	WriteJSON(w, http.StatusOK, resp)
}

func (h *SearchHandler) DeleteAutoTag(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}

	rawTag := chi.URLParam(r, "tag")
	tag, err := url.PathUnescape(rawTag)
	if err != nil {
		WriteError(w, &shared.ValidationError{Field: "tag", Message: "invalid url encoding"})
		return
	}

	actor := shared.ActorFromContext(r.Context())
	if err := h.service.DeleteAutoTag(r.Context(), actor, fileID, tag); err != nil {
		WriteError(w, err)
		return
	}

	WriteNoContent(w)
}
