package storage

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

const (
	objectKeyRandomBytes = 24
	maxAncestorWalkDepth = 100
)

type Config struct {
	UploadTicketTTL time.Duration
	DownloadURLTTL  time.Duration
	PreviewURLTTL   time.Duration
	DefaultLockTTL  time.Duration
}

type Dependencies struct {
	Repo         domain.Repository
	TxManager    application.TxManager
	Access       application.AccessChecker
	Signer       application.ObjectSigner
	QuotaReader  application.QuotaReader
	Activity     application.ActivityRecorder
	JobNotifier  application.JobNotifier
	PublishEvent func(action string, projectID, fileID, userID *int64)
	Config       Config
	Now          func() time.Time
}

type Service struct {
	repo         domain.Repository
	txManager    application.TxManager
	access       application.AccessChecker
	signer       application.ObjectSigner
	quotaReader  application.QuotaReader
	activity     application.ActivityRecorder
	jobNotifier  application.JobNotifier
	publishEvent func(action string, projectID, fileID, userID *int64)
	cfg          Config
	now          func() time.Time
}

func NewService(deps Dependencies) *Service {
	cfg := deps.Config
	if cfg.UploadTicketTTL <= 0 {
		cfg.UploadTicketTTL = domain.DefaultUploadTicketTTL
	}
	if cfg.DownloadURLTTL <= 0 {
		cfg.DownloadURLTTL = domain.DefaultDownloadURLTTL
	}
	if cfg.PreviewURLTTL <= 0 {
		cfg.PreviewURLTTL = domain.DefaultPreviewURLTTL
	}
	if cfg.DefaultLockTTL <= 0 {
		cfg.DefaultLockTTL = domain.DefaultLockTTL
	}

	nowFn := deps.Now
	if nowFn == nil {
		nowFn = time.Now
	}

	return &Service{
		repo:         deps.Repo,
		txManager:    deps.TxManager,
		access:       deps.Access,
		signer:       deps.Signer,
		quotaReader:  deps.QuotaReader,
		activity:     deps.Activity,
		jobNotifier:  deps.JobNotifier,
		publishEvent: deps.PublishEvent,
		cfg:          cfg,
		now:          nowFn,
	}
}

func (s *Service) emitEvent(action string, projectID, fileID, userID *int64) {
	if s.publishEvent != nil {
		s.publishEvent(action, projectID, fileID, userID)
	}
}

func (s *Service) requireAuthenticated(actor shared.Actor) error {
	if !actor.Authenticated || actor.UserID <= 0 {
		return shared.ErrUnauthorized
	}
	return nil
}

func (s *Service) ensureNotTrashedOrInTrashedFolder(ctx context.Context, node domain.FileNode) error {
	if node.IsTrashed() {
		return shared.ErrFileTrashed
	}
	hasTrashedAncestor, err := s.repo.HasTrashedAncestor(ctx, node.ID)
	if err != nil {
		return err
	}
	if hasTrashedAncestor {
		return shared.ErrFileTrashed
	}
	return nil
}

func (s *Service) ensureNoTrashedAncestor(ctx context.Context, nodeID int64) error {
	hasTrashedAncestor, err := s.repo.HasTrashedAncestor(ctx, nodeID)
	if err != nil {
		return err
	}
	if hasTrashedAncestor {
		return shared.ErrFileTrashed
	}
	return nil
}

func (s *Service) ensureNoForeignLock(ctx context.Context, fileID int64, actorUserID int64) error {
	lock, err := s.repo.GetActiveFileLock(ctx, fileID)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return nil
		}
		return err
	}
	if lock.IsHeldByOther(actorUserID, s.now()) {
		return lock.ToError()
	}
	return nil
}

func (s *Service) withinTx(ctx context.Context, fn func(ctx context.Context) error) error {
	if s.txManager == nil {
		return fn(ctx)
	}
	return s.txManager.WithinTransaction(ctx, fn)
}

func generateObjectKey(projectID int64) (string, error) {
	buf := make([]byte, objectKeyRandomBytes)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate object key: %w", err)
	}
	return fmt.Sprintf("blobs/%d/%s", projectID, hex.EncodeToString(buf)), nil
}
