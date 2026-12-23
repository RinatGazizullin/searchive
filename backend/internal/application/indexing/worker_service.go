package indexing

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultLeaseTTL      = 5 * time.Minute
	defaultPresignURLTTL = 10 * time.Minute
	defaultPollInterval  = 3 * time.Second
	maxWaitSeconds       = 30
)

var errJobCompleteConflict = errors.New("processing job completion conflict")

type WorkerServiceOptions struct {
	LeaseTTL      time.Duration
	PresignURLTTL time.Duration
	PollInterval  time.Duration
}

type WorkerService struct {
	repo         domainindexing.Repository
	txManager    application.TxManager
	signer       application.ObjectSigner
	notifier     application.JobNotifier
	activity     application.ActivityRecorder
	deduplicator *DeduplicationService
	leaseTTL     time.Duration
	urlTTL       time.Duration
	pollInterval time.Duration
}

func NewWorkerService(
	repo domainindexing.Repository,
	txManager application.TxManager,
	signer application.ObjectSigner,
	notifier application.JobNotifier,
	activity application.ActivityRecorder,
	opts WorkerServiceOptions,
) *WorkerService {
	leaseTTL := opts.LeaseTTL
	if leaseTTL <= 0 {
		leaseTTL = defaultLeaseTTL
	}
	urlTTL := opts.PresignURLTTL
	if urlTTL <= 0 {
		urlTTL = defaultPresignURLTTL
	}
	pollInterval := opts.PollInterval
	if pollInterval <= 0 {
		pollInterval = defaultPollInterval
	}
	return &WorkerService{
		repo:         repo,
		txManager:    txManager,
		signer:       signer,
		notifier:     notifier,
		activity:     activity,
		deduplicator: NewDeduplicationService(repo),
		leaseTTL:     leaseTTL,
		urlTTL:       urlTTL,
		pollInterval: pollInterval,
	}
}

type FetchJobInput struct {
	WorkerID    string
	WaitSeconds int32
}

type FetchJobResult struct {
	HasJob            bool
	JobID             int64
	JobType           domainindexing.JobType
	SnapshotID        int64
	FileKind          domainindexing.FileKind
	MimeType          string
	SourceDownloadURL string
	PreviewUploadURL  string
	FullTextUploadURL string
	DeleteURL         string
	LeaseSeconds      int32
	ExpectedSize      int64
	FileName          string
}

func (s *WorkerService) FetchNextJob(ctx context.Context, input FetchJobInput) (FetchJobResult, error) {
	result, found, err := s.tryAcquireAndSign(ctx)
	if err != nil {
		return FetchJobResult{}, err
	}
	if found {
		return result, nil
	}

	waitSec := input.WaitSeconds
	if waitSec <= 0 {
		return FetchJobResult{HasJob: false}, nil
	}
	if waitSec > maxWaitSeconds {
		waitSec = maxWaitSeconds
	}

	var notifyCh <-chan struct{}
	if s.notifier != nil {
		var unsub func()
		notifyCh, unsub = s.notifier.Subscribe()
		defer unsub()
	}

	result, found, err = s.tryAcquireAndSign(ctx)
	if err != nil {
		return FetchJobResult{}, err
	}
	if found {
		return result, nil
	}

	deadline := time.NewTimer(time.Duration(waitSec) * time.Second)
	defer deadline.Stop()

	ticker := time.NewTicker(s.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return FetchJobResult{HasJob: false}, ctx.Err()
		case <-deadline.C:
			return FetchJobResult{HasJob: false}, nil
		case <-notifyCh:
			result, found, err = s.tryAcquireAndSign(ctx)
			if err != nil {
				return FetchJobResult{}, err
			}
			if found {
				return result, nil
			}
		case <-ticker.C:
			result, found, err = s.tryAcquireAndSign(ctx)
			if err != nil {
				return FetchJobResult{}, err
			}
			if found {
				return result, nil
			}
		}
	}
}

func (s *WorkerService) tryAcquireAndSign(ctx context.Context) (FetchJobResult, bool, error) {
	acquired, err := s.repo.AcquireNextProcessingJob(ctx, s.leaseTTL)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return FetchJobResult{}, false, nil
		}
		return FetchJobResult{}, false, err
	}

	res, err := s.buildJobResult(ctx, acquired)
	if err != nil {
		_, _ = s.repo.FailProcessingJob(ctx, acquired.JobID, fmt.Sprintf("prepare job failed: %v", err))
		return FetchJobResult{}, false, err
	}
	return res, true, nil
}

func (s *WorkerService) buildJobResult(ctx context.Context, acquired domainindexing.AcquiredJob) (FetchJobResult, error) {
	if s.signer == nil {
		return FetchJobResult{}, shared.ErrStorageUnavailable
	}

	leaseSeconds := int32(s.leaseTTL.Seconds())
	switch acquired.JobType {
	case domainindexing.JobTypeProcessSnapshot:
		if acquired.SnapshotID == nil {
			return FetchJobResult{}, fmt.Errorf("%w: missing snapshot_id for process_snapshot job %d", shared.ErrInvalidTransition, acquired.JobID)
		}
		snap, err := s.repo.GetSnapshotInfo(ctx, *acquired.SnapshotID)
		if err != nil {
			return FetchJobResult{}, err
		}

		sourceKey := acquired.ObjectKey
		if sourceKey == "" {
			sourceKey = snap.BlobObjectKey
		}

		sourceURL, err := s.signer.PresignDownload(ctx, sourceKey, s.urlTTL)
		if err != nil {
			return FetchJobResult{}, err
		}

		previewKey := domainindexing.PreviewObjectKey(snap.SnapshotID)
		previewURL, err := s.signer.PresignUpload(ctx, previewKey, 0, s.urlTTL)
		if err != nil {
			return FetchJobResult{}, err
		}

		fullTextKey := domainindexing.FullTextObjectKey(snap.SnapshotID)
		fullTextURL, err := s.signer.PresignUpload(ctx, fullTextKey, 0, s.urlTTL)
		if err != nil {
			return FetchJobResult{}, err
		}

		mimeType := ""
		if snap.MimeType != nil {
			mimeType = *snap.MimeType
		}

		return FetchJobResult{
			HasJob:            true,
			JobID:             acquired.JobID,
			JobType:           acquired.JobType,
			SnapshotID:        snap.SnapshotID,
			FileKind:          snap.FileKind,
			MimeType:          mimeType,
			SourceDownloadURL: sourceURL.URL,
			PreviewUploadURL:  previewURL.URL,
			FullTextUploadURL: fullTextURL.URL,
			LeaseSeconds:      leaseSeconds,
			ExpectedSize:      snap.BlobSize,
			FileName:          snap.FileName,
		}, nil

	case domainindexing.JobTypeDeleteBlob:
		if acquired.ObjectKey == "" {
			return FetchJobResult{}, fmt.Errorf("%w: missing object_key for delete_blob job %d", shared.ErrInvalidTransition, acquired.JobID)
		}
		delURL, err := s.signer.PresignDelete(ctx, acquired.ObjectKey, s.urlTTL)
		if err != nil {
			return FetchJobResult{}, err
		}
		return FetchJobResult{
			HasJob:       true,
			JobID:        acquired.JobID,
			JobType:      acquired.JobType,
			DeleteURL:    delURL.URL,
			LeaseSeconds: leaseSeconds,
		}, nil

	default:
		return FetchJobResult{}, fmt.Errorf("%w: unsupported job_type %q", shared.ErrValidation, acquired.JobType)
	}
}

type PublishResultInput struct {
	JobID            int64
	Success          bool
	ErrorMessage     string
	SHA256           string
	ActualSize       int64
	PreviewUploaded  bool
	FullTextUploaded bool
	SnippetText      string
	FullText         string
	AutoTags         []string
	TakenAt          *time.Time
	CameraModel      *string
	Latitude         *float64
	Longitude        *float64
	Warnings         []string
}

type PublishResultOutput struct {
	Accepted     bool
	Deduplicated bool
}

func (s *WorkerService) PublishResult(ctx context.Context, input PublishResultInput) (PublishResultOutput, error) {
	if input.JobID <= 0 {
		return PublishResultOutput{}, &shared.ValidationError{Field: "job_id", Message: "must be a positive integer"}
	}

	job, err := s.repo.GetProcessingJobByID(ctx, input.JobID)
	if err != nil {
		return PublishResultOutput{}, err
	}

	if job.Status == domainindexing.JobStatusDone {
		return PublishResultOutput{Accepted: true, Deduplicated: false}, nil
	}
	if job.Status != domainindexing.JobStatusAcquired {
		return PublishResultOutput{}, fmt.Errorf("%w: job %d is in status %s", shared.ErrInvalidTransition, job.ID, job.Status)
	}

	if !input.Success {
		errMsg := strings.TrimSpace(input.ErrorMessage)
		if errMsg == "" {
			errMsg = "worker reported processing failure"
		}
		if _, err := s.repo.FailProcessingJob(ctx, job.ID, errMsg); err != nil {
			return PublishResultOutput{}, err
		}
		return PublishResultOutput{Accepted: true, Deduplicated: false}, nil
	}

	switch job.JobType {
	case domainindexing.JobTypeDeleteBlob:
		return s.completeDeleteBlobJob(ctx, job)
	case domainindexing.JobTypeProcessSnapshot:
		return s.completeProcessSnapshotJob(ctx, job, input)
	default:
		return PublishResultOutput{}, fmt.Errorf("%w: unsupported job_type %q", shared.ErrInvalidTransition, job.JobType)
	}
}

func (s *WorkerService) completeDeleteBlobJob(ctx context.Context, job domainindexing.ProcessingJob) (PublishResultOutput, error) {
	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if _, err := s.repo.CompleteProcessingJob(txCtx, job.ID); err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return errJobCompleteConflict
			}
			return err
		}
		if job.BlobID != nil {
			if err := s.repo.DeleteBlobByID(txCtx, *job.BlobID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return s.resolveCompletionError(ctx, job.ID, err)
	}
	return PublishResultOutput{Accepted: true, Deduplicated: false}, nil
}

func (s *WorkerService) completeProcessSnapshotJob(
	ctx context.Context,
	job domainindexing.ProcessingJob,
	input PublishResultInput,
) (PublishResultOutput, error) {
	if job.SnapshotID == nil {
		return PublishResultOutput{}, fmt.Errorf("%w: missing snapshot_id on job %d", shared.ErrInvalidTransition, job.ID)
	}
	if input.ActualSize < 0 {
		return PublishResultOutput{}, &shared.ValidationError{Field: "actual_size", Message: "must be non-negative"}
	}

	hash := strings.ToLower(strings.TrimSpace(input.SHA256))
	if !domainindexing.IsValidSHA256(hash) {
		return PublishResultOutput{}, &shared.ValidationError{Field: "sha256", Message: "must be a 64-character hex string"}
	}

	var deduplicated bool
	var sizeMismatchErr error

	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		snap, err := s.repo.GetSnapshotInfo(txCtx, *job.SnapshotID)
		if err != nil {
			return err
		}

		if snap.BlobSize > 0 && input.ActualSize != snap.BlobSize {
			msg := fmt.Sprintf("actual size %d does not match expected size %d", input.ActualSize, snap.BlobSize)
			if _, failErr := s.repo.FailProcessingJob(txCtx, job.ID, msg); failErr != nil {
				return failErr
			}
			sizeMismatchErr = &shared.ValidationError{Field: "actual_size", Message: msg}
			return nil
		}

		sizeToStore := input.ActualSize
		if sizeToStore == 0 && snap.BlobSize > 0 {
			sizeToStore = snap.BlobSize
		}

		if _, err := s.repo.UpdateBlobHashAndSize(txCtx, snap.BlobID, hash, sizeToStore); err != nil {
			return err
		}

		dedup, err := s.deduplicator.DeduplicateSnapshot(
			txCtx,
			snap.SnapshotID,
			snap.BlobID,
			snap.BlobOwnerID,
			hash,
			sizeToStore,
		)
		if err != nil {
			return err
		}
		deduplicated = dedup

		var previewKey, fullTextKey *string
		if input.PreviewUploaded {
			k := domainindexing.PreviewObjectKey(snap.SnapshotID)
			previewKey = &k
		}
		if input.FullTextUploaded {
			k := domainindexing.FullTextObjectKey(snap.SnapshotID)
			fullTextKey = &k
		}
		if previewKey != nil || fullTextKey != nil {
			if err := s.repo.UpdateSnapshotArtifacts(txCtx, snap.SnapshotID, previewKey, fullTextKey); err != nil {
				return err
			}
		}

		snippetSource := input.SnippetText
		if snippetSource == "" {
			snippetSource = input.FullText
		}
		var snippetPtr *string
		if truncated := domainindexing.TruncateUTF8Bytes(snippetSource, domainindexing.MaxSnippetBytes); truncated != "" {
			snippetPtr = &truncated
		}

		var fullTextPtr *string
		if input.FullText != "" {
			ft := input.FullText
			fullTextPtr = &ft
		}

		autoTags := domainindexing.NormalizeTags(input.AutoTags)

		var cameraModel *string
		if input.CameraModel != nil {
			trimmed := strings.TrimSpace(*input.CameraModel)
			if trimmed != "" {
				cameraModel = &trimmed
			}
		}

		var latPtr, lonPtr *float64
		if input.Latitude != nil && *input.Latitude >= -90 && *input.Latitude <= 90 {
			lat := *input.Latitude
			latPtr = &lat
		}
		if input.Longitude != nil && *input.Longitude >= -180 && *input.Longitude <= 180 {
			lon := *input.Longitude
			lonPtr = &lon
		}

		if _, err := s.repo.UpsertFileContent(txCtx, domainindexing.UpsertFileContentParams{
			SnapshotID:  snap.SnapshotID,
			SnippetText: snippetPtr,
			AutoTags:    autoTags,
			TakenAt:     input.TakenAt,
			CameraModel: cameraModel,
			Latitude:    latPtr,
			Longitude:   lonPtr,
			FullText:    fullTextPtr,
		}); err != nil {
			return err
		}

		if _, err := s.repo.CompleteProcessingJob(txCtx, job.ID); err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return errJobCompleteConflict
			}
			return err
		}

		if s.activity != nil {
			projectID := snap.ProjectID
			fileID := snap.FileID
			var targets []int64
			if snap.ModifiedBy != nil {
				targets = []int64{*snap.ModifiedBy}
			}
			details, marshalErr := json.Marshal(map[string]any{
				"snapshot_id":      snap.SnapshotID,
				"version":          snap.Version,
				"deduplicated":     deduplicated,
				"preview_uploaded": input.PreviewUploaded,
				"auto_tags_count":  len(autoTags),
				"warnings":         input.Warnings,
			})
			if marshalErr != nil {
				return marshalErr
			}
			if err := s.activity.Record(txCtx, application.ActivityEvent{
				ProjectID:     &projectID,
				FileID:        &fileID,
				UserID:        snap.ModifiedBy,
				TargetUserIDs: targets,
				Action:        "snapshot.processed",
				Details:       details,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return s.resolveCompletionError(ctx, job.ID, err)
	}
	if sizeMismatchErr != nil {
		return PublishResultOutput{Accepted: false}, sizeMismatchErr
	}

	if deduplicated && s.notifier != nil {
		s.notifier.Notify()
	}

	return PublishResultOutput{Accepted: true, Deduplicated: deduplicated}, nil
}

func (s *WorkerService) resolveCompletionError(ctx context.Context, jobID int64, err error) (PublishResultOutput, error) {
	if !errors.Is(err, errJobCompleteConflict) {
		return PublishResultOutput{}, err
	}
	current, lookupErr := s.repo.GetProcessingJobByID(ctx, jobID)
	if lookupErr != nil {
		return PublishResultOutput{}, lookupErr
	}
	if current.Status == domainindexing.JobStatusDone {
		return PublishResultOutput{Accepted: true, Deduplicated: false}, nil
	}
	return PublishResultOutput{}, fmt.Errorf("%w: job %d is in status %s", shared.ErrInvalidTransition, jobID, current.Status)
}
