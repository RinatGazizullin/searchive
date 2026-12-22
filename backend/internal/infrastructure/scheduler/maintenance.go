package scheduler

import (
	"context"
	"log/slog"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
)

const (
	defaultExpireInterval     = 30 * time.Second
	defaultPurgeInterval      = time.Hour
	defaultTrashRetentionDays = 30
)

type ExpireStats struct {
	ExpiredLocks       int32
	ExpiredTickets     int32
	ExpiredInvitations int32
	ExpiredTransfers   int32
	ReclaimedJobs      int32
}

type PurgedNode struct {
	ID        int64
	ProjectID int64
	Name      string
}

type MaintenanceRepository interface {
	ExpireStaleRecords(ctx context.Context) (ExpireStats, error)
	PurgeExpiredTrashedNodes(ctx context.Context, before time.Time) ([]PurgedNode, error)
}

type Options struct {
	ExpireInterval     time.Duration
	PurgeInterval      time.Duration
	TrashRetentionDays int
	Now                func() time.Time
}

type MaintenanceScheduler struct {
	repo               MaintenanceRepository
	notifier           application.JobNotifier
	logger             *slog.Logger
	expireInterval     time.Duration
	purgeInterval      time.Duration
	trashRetentionDays int
	now                func() time.Time
}

func NewMaintenanceScheduler(
	repo MaintenanceRepository,
	notifier application.JobNotifier,
	logger *slog.Logger,
	opts Options,
) *MaintenanceScheduler {
	if logger == nil {
		logger = slog.Default()
	}
	expireInterval := opts.ExpireInterval
	if expireInterval <= 0 {
		expireInterval = defaultExpireInterval
	}
	purgeInterval := opts.PurgeInterval
	if purgeInterval <= 0 {
		purgeInterval = defaultPurgeInterval
	}
	retentionDays := opts.TrashRetentionDays
	if retentionDays <= 0 {
		retentionDays = defaultTrashRetentionDays
	}
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = time.Now
	}
	return &MaintenanceScheduler{
		repo:               repo,
		notifier:           notifier,
		logger:             logger,
		expireInterval:     expireInterval,
		purgeInterval:      purgeInterval,
		trashRetentionDays: retentionDays,
		now:                nowFn,
	}
}

func (s *MaintenanceScheduler) Run(ctx context.Context) {
	expireTicker := time.NewTicker(s.expireInterval)
	defer expireTicker.Stop()

	purgeTicker := time.NewTicker(s.purgeInterval)
	defer purgeTicker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-expireTicker.C:
			if _, err := s.RunExpireOnce(ctx); err != nil && ctx.Err() == nil {
				s.logger.ErrorContext(ctx, "expire stale records failed", slog.String("error", err.Error()))
			}
		case <-purgeTicker.C:
			if _, err := s.RunPurgeOnce(ctx); err != nil && ctx.Err() == nil {
				s.logger.ErrorContext(ctx, "purge expired trashed nodes failed", slog.String("error", err.Error()))
			}
		}
	}
}

func (s *MaintenanceScheduler) RunExpireOnce(ctx context.Context) (ExpireStats, error) {
	stats, err := s.repo.ExpireStaleRecords(ctx)
	if err != nil {
		return ExpireStats{}, err
	}
	if stats.ReclaimedJobs > 0 && s.notifier != nil {
		s.notifier.Notify()
	}
	if stats.ExpiredLocks > 0 || stats.ExpiredTickets > 0 || stats.ExpiredInvitations > 0 || stats.ExpiredTransfers > 0 || stats.ReclaimedJobs > 0 {
		s.logger.InfoContext(ctx, "expired stale records",
			slog.Int("expired_locks", int(stats.ExpiredLocks)),
			slog.Int("expired_tickets", int(stats.ExpiredTickets)),
			slog.Int("expired_invitations", int(stats.ExpiredInvitations)),
			slog.Int("expired_transfers", int(stats.ExpiredTransfers)),
			slog.Int("reclaimed_jobs", int(stats.ReclaimedJobs)),
		)
	}
	return stats, nil
}

func (s *MaintenanceScheduler) RunPurgeOnce(ctx context.Context) ([]PurgedNode, error) {
	cutoff := s.now().UTC().Add(-time.Duration(s.trashRetentionDays) * 24 * time.Hour)
	purged, err := s.repo.PurgeExpiredTrashedNodes(ctx, cutoff)
	if err != nil {
		return nil, err
	}
	if len(purged) > 0 {
		if s.notifier != nil {
			s.notifier.Notify()
		}
		s.logger.InfoContext(ctx, "purged expired trashed nodes",
			slog.Int("count", len(purged)),
			slog.Time("cutoff", cutoff),
		)
	}
	return purged, nil
}
