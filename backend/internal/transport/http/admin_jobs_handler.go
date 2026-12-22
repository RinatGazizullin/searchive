package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type AdminJobsService interface {
	ListJobs(ctx context.Context, actor shared.Actor, input appindexing.ListJobsInput) ([]domainindexing.ProcessingJob, error)
	RetryJob(ctx context.Context, actor shared.Actor, jobID int64) (domainindexing.ProcessingJob, error)
}

type AdminJobsHandler struct {
	service AdminJobsService
}

func NewAdminJobsHandler(service AdminJobsService) *AdminJobsHandler {
	return &AdminJobsHandler{service: service}
}

func (h *AdminJobsHandler) RegisterRoutes(r chi.Router) {
	r.Get("/_admin/api/jobs", h.ListJobs)
	r.Post("/_admin/api/jobs/{jobId}/retry", h.RetryJob)
}

type processingJobDTO struct {
	ID              int64      `json:"id"`
	JobType         string     `json:"job_type"`
	SnapshotID      *int64     `json:"snapshot_id"`
	BlobID          *int64     `json:"blob_id"`
	TargetObjectKey *string    `json:"target_object_key"`
	Status          string     `json:"status"`
	Attempts        int32      `json:"attempts"`
	MaxAttempts     int32      `json:"max_attempts"`
	NextRetryAt     time.Time  `json:"next_retry_at"`
	AcquiredAt      *time.Time `json:"acquired_at"`
	LeaseExpiresAt  *time.Time `json:"lease_expires_at"`
	ErrorMessage    *string    `json:"error_message"`
	CreatedAt       time.Time  `json:"created_at"`
}

func toProcessingJobDTO(job domainindexing.ProcessingJob) processingJobDTO {
	return processingJobDTO{
		ID:              job.ID,
		JobType:         string(job.JobType),
		SnapshotID:      job.SnapshotID,
		BlobID:          job.BlobID,
		TargetObjectKey: job.TargetObjectKey,
		Status:          string(job.Status),
		Attempts:        job.Attempts,
		MaxAttempts:     job.MaxAttempts,
		NextRetryAt:     job.NextRetryAt,
		AcquiredAt:      job.AcquiredAt,
		LeaseExpiresAt:  job.LeaseExpiresAt,
		ErrorMessage:    job.ErrorMessage,
		CreatedAt:       job.CreatedAt,
	}
}

func (h *AdminJobsHandler) ListJobs(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	var status *domainindexing.JobStatus
	if raw := strings.TrimSpace(query.Get("status")); raw != "" {
		s := domainindexing.JobStatus(raw)
		status = &s
	}

	var jobType *domainindexing.JobType
	if raw := strings.TrimSpace(query.Get("job_type")); raw != "" {
		jt := domainindexing.JobType(raw)
		jobType = &jt
	}

	page := ParsePage(r, 50, 200)
	actor := shared.ActorFromContext(r.Context())

	jobs, err := h.service.ListJobs(r.Context(), actor, appindexing.ListJobsInput{
		Status:  status,
		JobType: jobType,
		Page:    page,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	resp := make([]processingJobDTO, 0, len(jobs))
	for _, job := range jobs {
		resp = append(resp, toProcessingJobDTO(job))
	}

	WriteJSON(w, http.StatusOK, resp)
}

func (h *AdminJobsHandler) RetryJob(w http.ResponseWriter, r *http.Request) {
	jobID, err := ParseInt64Param(r, "jobId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	job, err := h.service.RetryJob(r.Context(), actor, jobID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, toProcessingJobDTO(job))
}
