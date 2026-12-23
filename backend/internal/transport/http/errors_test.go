package http_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

func TestWriteErrorStructured(t *testing.T) {
	rec := httptest.NewRecorder()
	exp := time.Date(2026, 12, 21, 18, 0, 0, 0, time.UTC)
	httptransport.WriteError(rec, &shared.FileLockedError{
		FileID:           7,
		LockedBy:         3,
		LockedByUsername: "bob",
		ExpiresAt:        exp,
	})

	if rec.Code != http.StatusLocked {
		t.Fatalf("expected 423, got %d", rec.Code)
	}

	var resp httptransport.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error.Code != "FILE_LOCKED" || resp.Error.Details["locked_by_username"] != "bob" {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestWriteErrorQuotaAndAccessRequestable(t *testing.T) {
	rec := httptest.NewRecorder()
	httptransport.WriteError(rec, &shared.QuotaExceededError{OwnerID: 1, Requested: 100, Available: 10})
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413, got %d", rec.Code)
	}

	rec2 := httptest.NewRecorder()
	httptransport.WriteError(rec2, shared.ErrAccessDeniedRequestable)
	if rec2.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec2.Code)
	}
	var resp httptransport.ErrorResponse
	if err := json.Unmarshal(rec2.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp.Error.Code != "ACCESS_DENIED_REQUESTABLE" {
		t.Fatalf("expected ACCESS_DENIED_REQUESTABLE, got %q", resp.Error.Code)
	}

	nodeID := int64(42)
	rec3 := httptest.NewRecorder()
	httptransport.WriteError(rec3, &shared.AccessDeniedRequestableError{ProjectID: 7, NodeID: &nodeID})
	if rec3.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", rec3.Code)
	}
	var resp3 httptransport.ErrorResponse
	if err := json.Unmarshal(rec3.Body.Bytes(), &resp3); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if resp3.Error.Code != "ACCESS_DENIED_REQUESTABLE" || resp3.Error.Details["project_id"] != float64(7) || resp3.Error.Details["node_id"] != float64(42) {
		t.Fatalf("unexpected structured ACCESS_DENIED_REQUESTABLE response: %+v", resp3)
	}
}
