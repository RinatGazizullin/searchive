package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type stubAdminJobsService struct {
	lastListInput appindexing.ListJobsInput
	lastRetryID   int64
	jobs          []domainindexing.ProcessingJob
	retriedJob    domainindexing.ProcessingJob
	listErr       error
	retryErr      error
}

func (s *stubAdminJobsService) ListJobs(_ context.Context, _ shared.Actor, input appindexing.ListJobsInput) ([]domainindexing.ProcessingJob, error) {
	s.lastListInput = input
	if s.listErr != nil {
		return nil, s.listErr
	}
	return s.jobs, nil
}

func (s *stubAdminJobsService) RetryJob(_ context.Context, _ shared.Actor, jobID int64) (domainindexing.ProcessingJob, error) {
	s.lastRetryID = jobID
	if s.retryErr != nil {
		return domainindexing.ProcessingJob{}, s.retryErr
	}
	return s.retriedJob, nil
}

func TestAdminJobsHandlerListAndRetry(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	snapID := int64(55)
	errMsg := "timeout"
	svc := &stubAdminJobsService{
		jobs: []domainindexing.ProcessingJob{
			{
				ID:           1,
				JobType:      domainindexing.JobTypeProcessSnapshot,
				SnapshotID:   &snapID,
				Status:       domainindexing.JobStatusFailed,
				Attempts:     5,
				MaxAttempts:  5,
				NextRetryAt:  now,
				ErrorMessage: &errMsg,
				CreatedAt:    now,
			},
		},
		retriedJob: domainindexing.ProcessingJob{
			ID:          1,
			JobType:     domainindexing.JobTypeProcessSnapshot,
			SnapshotID:  &snapID,
			Status:      domainindexing.JobStatusPending,
			Attempts:    0,
			MaxAttempts: 5,
			NextRetryAt: now,
			CreatedAt:   now,
		},
	}

	router := chi.NewRouter()
	httptransport.NewAdminJobsHandler(svc).RegisterRoutes(router)

	adminCtx := shared.WithActor(context.Background(), shared.Actor{
		UserID:        1,
		Authenticated: true,
		SystemRole:    shared.SystemRoleAdmin,
	})

	req := httptest.NewRequest(http.MethodGet, "/_admin/api/jobs?status=failed&job_type=process_snapshot&limit=20&offset=5", nil).WithContext(adminCtx)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}
	if svc.lastListInput.Status == nil || *svc.lastListInput.Status != domainindexing.JobStatusFailed ||
		svc.lastListInput.JobType == nil || *svc.lastListInput.JobType != domainindexing.JobTypeProcessSnapshot ||
		svc.lastListInput.Page.Limit != 20 || svc.lastListInput.Page.Offset != 5 {
		t.Fatalf("unexpected parsed list input: %+v", svc.lastListInput)
	}

	var listResp []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(listResp) != 1 || listResp[0]["status"] != "failed" || listResp[0]["error_message"] != "timeout" {
		t.Fatalf("unexpected jobs payload: %+v", listResp)
	}

	retryReq := httptest.NewRequest(http.MethodPost, "/_admin/api/jobs/1/retry", nil).WithContext(adminCtx)
	retryRec := httptest.NewRecorder()
	router.ServeHTTP(retryRec, retryReq)

	if retryRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on retry, got %d: %s", retryRec.Code, retryRec.Body.String())
	}
	if svc.lastRetryID != 1 {
		t.Fatalf("expected retry job id 1, got %d", svc.lastRetryID)
	}

	var retryResp map[string]any
	if err := json.Unmarshal(retryRec.Body.Bytes(), &retryResp); err != nil {
		t.Fatalf("decode retry response: %v", err)
	}
	if retryResp["status"] != "pending" {
		t.Fatalf("expected pending status, got %+v", retryResp)
	}

	badIDReq := httptest.NewRequest(http.MethodPost, "/_admin/api/jobs/abc/retry", nil).WithContext(adminCtx)
	badIDRec := httptest.NewRecorder()
	router.ServeHTTP(badIDRec, badIDReq)
	if badIDRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid jobId, got %d", badIDRec.Code)
	}

	svc.retryErr = shared.ErrInvalidTransition
	conflictReq := httptest.NewRequest(http.MethodPost, "/_admin/api/jobs/2/retry", nil).WithContext(adminCtx)
	conflictRec := httptest.NewRecorder()
	router.ServeHTTP(conflictRec, conflictReq)
	if conflictRec.Code != http.StatusConflict {
		t.Fatalf("expected 409 for invalid transition, got %d", conflictRec.Code)
	}
}
