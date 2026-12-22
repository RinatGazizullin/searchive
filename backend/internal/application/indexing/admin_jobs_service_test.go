package indexing_test

import (
	"context"
	"errors"
	"testing"
	"time"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestAdminJobsServiceListAndRetry(t *testing.T) {
	repo := newFakeIndexingRepo()
	repo.jobs[1] = domainindexing.ProcessingJob{
		ID:          1,
		JobType:     domainindexing.JobTypeProcessSnapshot,
		Status:      domainindexing.JobStatusFailed,
		Attempts:    5,
		MaxAttempts: 5,
	}
	repo.jobs[2] = domainindexing.ProcessingJob{
		ID:          2,
		JobType:     domainindexing.JobTypeDeleteBlob,
		Status:      domainindexing.JobStatusDone,
		Attempts:    1,
		MaxAttempts: 5,
	}

	notifier := appindexing.NewNotifier()
	notifyCh, unsub := notifier.Subscribe()
	defer unsub()

	svc := appindexing.NewAdminJobsService(repo, &stubAccessChecker{}, notifier)
	admin := shared.Actor{UserID: 1, Authenticated: true, SystemRole: shared.SystemRoleAdmin}
	regular := shared.Actor{UserID: 2, Authenticated: true, SystemRole: shared.SystemRoleUser}

	if _, err := svc.ListJobs(context.Background(), regular, appindexing.ListJobsInput{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-admin, got %v", err)
	}

	failed := domainindexing.JobStatusFailed
	jobs, err := svc.ListJobs(context.Background(), admin, appindexing.ListJobsInput{Status: &failed})
	if err != nil {
		t.Fatalf("ListJobs: %v", err)
	}
	if len(jobs) != 1 || jobs[0].ID != 1 {
		t.Fatalf("expected 1 failed job, got %+v", jobs)
	}

	if _, err := svc.RetryJob(context.Background(), admin, 2); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition for done job, got %v", err)
	}
	if _, err := svc.RetryJob(context.Background(), admin, 999); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown job, got %v", err)
	}

	retried, err := svc.RetryJob(context.Background(), admin, 1)
	if err != nil {
		t.Fatalf("RetryJob: %v", err)
	}
	if retried.Status != domainindexing.JobStatusPending || retried.Attempts != 0 {
		t.Fatalf("unexpected retried job: %+v", retried)
	}

	select {
	case <-notifyCh:
	case <-time.After(time.Second):
		t.Fatal("expected notifier wakeup on job retry")
	}
}
