package indexing

import (
	"context"
	"errors"
	"fmt"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultAdminJobsLimit = 50
	maxAdminJobsLimit     = 200
)

type ListJobsInput struct {
	Status  *domainindexing.JobStatus
	JobType *domainindexing.JobType
	Page    shared.Page
}

type AdminJobsService struct {
	repo     domainindexing.Repository
	access   application.AccessChecker
	notifier application.JobNotifier
}

func NewAdminJobsService(
	repo domainindexing.Repository,
	access application.AccessChecker,
	notifier application.JobNotifier,
) *AdminJobsService {
	return &AdminJobsService{
		repo:     repo,
		access:   access,
		notifier: notifier,
	}
}

func (s *AdminJobsService) ListJobs(ctx context.Context, actor shared.Actor, input ListJobsInput) ([]domainindexing.ProcessingJob, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleAdmin); err != nil {
		return nil, err
	}
	if input.Status != nil && !input.Status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid job status"}
	}
	if input.JobType != nil && !input.JobType.Valid() {
		return nil, &shared.ValidationError{Field: "job_type", Message: "invalid job type"}
	}

	page := input.Page.Normalize(defaultAdminJobsLimit, maxAdminJobsLimit)
	return s.repo.ListProcessingJobs(ctx, domainindexing.JobFilter{
		Status:  input.Status,
		JobType: input.JobType,
		Limit:   page.Limit,
		Offset:  page.Offset,
	})
}

func (s *AdminJobsService) RetryJob(ctx context.Context, actor shared.Actor, jobID int64) (domainindexing.ProcessingJob, error) {
	if !actor.Authenticated {
		return domainindexing.ProcessingJob{}, shared.ErrUnauthorized
	}
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleAdmin); err != nil {
		return domainindexing.ProcessingJob{}, err
	}
	if jobID <= 0 {
		return domainindexing.ProcessingJob{}, &shared.ValidationError{Field: "job_id", Message: "must be a positive integer"}
	}

	job, err := s.repo.RetryProcessingJob(ctx, jobID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			existing, lookupErr := s.repo.GetProcessingJobByID(ctx, jobID)
			if lookupErr != nil {
				return domainindexing.ProcessingJob{}, lookupErr
			}
			return domainindexing.ProcessingJob{}, fmt.Errorf("%w: job %d has status %s, only failed jobs can be retried", shared.ErrInvalidTransition, existing.ID, existing.Status)
		}
		return domainindexing.ProcessingJob{}, err
	}

	if s.notifier != nil {
		s.notifier.Notify()
	}

	return job, nil
}
