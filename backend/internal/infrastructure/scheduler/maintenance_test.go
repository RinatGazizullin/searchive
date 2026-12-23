package scheduler_test

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/scheduler"
)

type fakeMaintenanceRepo struct {
	mu           sync.Mutex
	expireCalls  atomic.Int32
	purgeCalls   atomic.Int32
	expireStats  scheduler.ExpireStats
	expireErr    error
	purgedNodes  []scheduler.PurgedNode
	purgeErr     error
	lastPurgeCut time.Time
}

func (r *fakeMaintenanceRepo) ExpireStaleRecords(_ context.Context) (scheduler.ExpireStats, error) {
	r.expireCalls.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.expireErr != nil {
		return scheduler.ExpireStats{}, r.expireErr
	}
	return r.expireStats, nil
}

func (r *fakeMaintenanceRepo) PurgeExpiredTrashedNodes(_ context.Context, before time.Time) ([]scheduler.PurgedNode, error) {
	r.purgeCalls.Add(1)
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastPurgeCut = before
	if r.purgeErr != nil {
		return nil, r.purgeErr
	}
	return r.purgedNodes, nil
}

func TestMaintenanceSchedulerRunOnceAndNotify(t *testing.T) {
	fixedNow := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	repo := &fakeMaintenanceRepo{
		expireStats: scheduler.ExpireStats{
			ExpiredLocks:  1,
			ReclaimedJobs: 2,
		},
		purgedNodes: []scheduler.PurgedNode{
			{ID: 10, ProjectID: 1, Name: "old.pdf"},
		},
	}
	notifier := appindexing.NewNotifier()
	notifyCh, unsub := notifier.Subscribe()
	defer unsub()

	sched := scheduler.NewMaintenanceScheduler(repo, notifier, nil, scheduler.Options{
		TrashRetentionDays: 30,
		Now:                func() time.Time { return fixedNow },
	})

	stats, err := sched.RunExpireOnce(context.Background())
	if err != nil {
		t.Fatalf("RunExpireOnce: %v", err)
	}
	if stats.ReclaimedJobs != 2 {
		t.Fatalf("expected 2 reclaimed jobs, got %d", stats.ReclaimedJobs)
	}
	select {
	case <-notifyCh:
	case <-time.After(time.Second):
		t.Fatal("expected notifier signal when jobs reclaimed")
	}

	purged, err := sched.RunPurgeOnce(context.Background())
	if err != nil {
		t.Fatalf("RunPurgeOnce: %v", err)
	}
	if len(purged) != 1 {
		t.Fatalf("expected 1 purged node, got %d", len(purged))
	}
	expectedCutoff := fixedNow.Add(-30 * 24 * time.Hour)
	if !repo.lastPurgeCut.Equal(expectedCutoff) {
		t.Fatalf("expected cutoff %v, got %v", expectedCutoff, repo.lastPurgeCut)
	}
	select {
	case <-notifyCh:
	case <-time.After(time.Second):
		t.Fatal("expected notifier signal when trashed nodes purged")
	}
}

func TestMaintenanceSchedulerPeriodicRunAndCancellation(t *testing.T) {
	repo := &fakeMaintenanceRepo{
		expireErr: errors.New("transient db error"),
	}
	sched := scheduler.NewMaintenanceScheduler(repo, nil, nil, scheduler.Options{
		ExpireInterval: 15 * time.Millisecond,
		PurgeInterval:  25 * time.Millisecond,
	})

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Millisecond)
	defer cancel()

	sched.Run(ctx)

	if repo.expireCalls.Load() < 2 {
		t.Fatalf("expected at least 2 expire ticks, got %d", repo.expireCalls.Load())
	}
	if repo.purgeCalls.Load() < 1 {
		t.Fatalf("expected at least 1 purge tick, got %d", repo.purgeCalls.Load())
	}
}
