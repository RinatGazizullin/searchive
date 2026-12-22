package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type ActivityService interface {
	GetSyncFeed(ctx context.Context, actor shared.Actor, since time.Time, limit int32) (domainactivity.SyncFeed, error)
	ListFileActivity(ctx context.Context, actor shared.Actor, fileID int64, page shared.Page) ([]domainactivity.Event, error)
	ListProjectActivity(ctx context.Context, actor shared.Actor, projectID int64, page shared.Page) ([]domainactivity.Event, error)
}

type ActivityHandler struct {
	service ActivityService
}

func NewActivityHandler(service ActivityService) *ActivityHandler {
	return &ActivityHandler{service: service}
}

type activityLogDTO struct {
	ID            int64           `json:"id"`
	ProjectID     *int64          `json:"project_id"`
	ProjectName   *string         `json:"project_name"`
	FileID        *int64          `json:"file_id"`
	FileName      *string         `json:"file_name"`
	NodeType      *string         `json:"node_type"`
	UserID        *int64          `json:"user_id"`
	ActorUsername *string         `json:"actor_username"`
	TargetUserIDs []int64         `json:"target_user_ids"`
	Action        string          `json:"action"`
	Details       json.RawMessage `json:"details"`
	CreatedAt     time.Time       `json:"created_at"`
}

type syncFeedResponseDTO struct {
	Events      []activityLogDTO `json:"events"`
	UnreadCount int              `json:"unread_count"`
	ServerTime  time.Time        `json:"server_time"`
}

func (h *ActivityHandler) GetSyncFeed(w http.ResponseWriter, r *http.Request) {
	sinceRaw := strings.TrimSpace(r.URL.Query().Get("since"))
	if sinceRaw == "" {
		WriteError(w, &shared.ValidationError{Field: "since", Message: "since query parameter is required"})
		return
	}
	since, err := time.Parse(time.RFC3339Nano, sinceRaw)
	if err != nil {
		WriteError(w, &shared.ValidationError{Field: "since", Message: "must be an RFC3339 timestamp"})
		return
	}

	var limit int32 = 50
	if rawLimit := strings.TrimSpace(r.URL.Query().Get("limit")); rawLimit != "" {
		parsed, err := strconv.ParseInt(rawLimit, 10, 32)
		if err != nil || parsed <= 0 {
			WriteError(w, &shared.ValidationError{Field: "limit", Message: "must be a positive integer"})
			return
		}
		limit = int32(parsed)
	}

	feed, err := h.service.GetSyncFeed(r.Context(), shared.ActorFromContext(r.Context()), since, limit)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, syncFeedResponseDTO{
		Events:      mapActivityEventsToDTO(feed.Events),
		UnreadCount: feed.UnreadCount,
		ServerTime:  feed.ServerTime,
	})
}

func (h *ActivityHandler) ListFileActivity(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)
	events, err := h.service.ListFileActivity(r.Context(), shared.ActorFromContext(r.Context()), fileID, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapActivityEventsToDTO(events))
}

func (h *ActivityHandler) ListProjectActivity(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)
	events, err := h.service.ListProjectActivity(r.Context(), shared.ActorFromContext(r.Context()), projectID, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapActivityEventsToDTO(events))
}

func mapActivityEventToDTO(event domainactivity.Event) activityLogDTO {
	targets := event.TargetUserIDs
	if targets == nil {
		targets = []int64{}
	}
	var details json.RawMessage
	if len(event.Details) > 0 {
		details = event.Details
	}
	return activityLogDTO{
		ID:            event.ID,
		ProjectID:     event.ProjectID,
		ProjectName:   event.ProjectName,
		FileID:        event.FileID,
		FileName:      event.FileName,
		NodeType:      event.NodeType,
		UserID:        event.UserID,
		ActorUsername: event.ActorUsername,
		TargetUserIDs: targets,
		Action:        event.Action,
		Details:       details,
		CreatedAt:     event.CreatedAt,
	}
}

func mapActivityEventsToDTO(items []domainactivity.Event) []activityLogDTO {
	out := make([]activityLogDTO, 0, len(items))
	for _, event := range items {
		out = append(out, mapActivityEventToDTO(event))
	}
	return out
}
