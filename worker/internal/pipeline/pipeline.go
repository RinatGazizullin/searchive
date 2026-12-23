package pipeline

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf8"

	workerpb "github.com/RinatGazizullin/searchive/gen/go/worker/v1"
	"github.com/RinatGazizullin/searchive/worker/internal/client"
	"github.com/RinatGazizullin/searchive/worker/internal/config"
	"github.com/RinatGazizullin/searchive/worker/internal/runner"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type JobService interface {
	FetchJob(ctx context.Context, workerID string, waitSeconds int32) (*workerpb.FetchJobResponse, error)
	PublishResultWithRetry(
		ctx context.Context,
		req *workerpb.PublishResultRequest,
		maxAttempts int,
		initialBackoff time.Duration,
		maxBackoff time.Duration,
	) (*workerpb.PublishResultResponse, error)
}

type BlobTransfer interface {
	DownloadToFile(ctx context.Context, rawURL, destPath string) (int64, error)
	UploadFile(ctx context.Context, rawURL, srcPath, contentType string) error
	DeleteObject(ctx context.Context, rawURL string) error
}

type Pipeline struct {
	jobs      JobService
	blobs     BlobTransfer
	processor runner.Processor
	cfg       config.Config
	logger    *slog.Logger
}

func New(
	jobs JobService,
	blobs BlobTransfer,
	processor runner.Processor,
	cfg config.Config,
	logger *slog.Logger,
) *Pipeline {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &Pipeline{
		jobs:      jobs,
		blobs:     blobs,
		processor: processor,
		cfg:       cfg,
		logger:    logger,
	}
}

func (p *Pipeline) Run(ctx context.Context) error {
	workers := p.cfg.Concurrency
	if workers < 1 {
		workers = 1
	}

	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		workerID := fmt.Sprintf("%s-%d", p.cfg.WorkerID, i+1)
		go func(id string) {
			defer wg.Done()
			p.runLoop(ctx, id)
		}(workerID)
	}

	wg.Wait()
	return ctx.Err()
}

func (p *Pipeline) runLoop(ctx context.Context, workerID string) {
	attempt := 0
	for {
		if ctx.Err() != nil {
			return
		}

		fetchTimeout := time.Duration(p.cfg.FetchWaitSeconds)*time.Second + 15*time.Second
		fetchCtx, cancel := context.WithTimeout(ctx, fetchTimeout)
		job, err := p.jobs.FetchJob(fetchCtx, workerID, p.cfg.FetchWaitSeconds)
		cancel()

		if err != nil {
			if ctx.Err() != nil {
				return
			}
			delay := client.BackoffDuration(attempt, p.cfg.BackoffInitial, p.cfg.BackoffMax)
			attempt++
			p.logger.Warn("fetch job failed, backing off", "worker_id", workerID, "error", err, "backoff", delay)
			timer := time.NewTimer(delay)
			select {
			case <-ctx.Done():
				timer.Stop()
				return
			case <-timer.C:
			}
			continue
		}

		attempt = 0
		if job == nil || !job.GetHasJob() {
			continue
		}

		if err := p.ProcessJob(ctx, job); err != nil {
			p.logger.Error("job publish failed", "worker_id", workerID, "job_id", job.GetJobId(), "error", err)
		}
	}
}

func (p *Pipeline) ProcessJob(ctx context.Context, job *workerpb.FetchJobResponse) error {
	jobTimeout := p.cfg.JobTimeout
	if lease := time.Duration(job.GetLeaseSeconds()) * time.Second; lease > 0 && lease < jobTimeout {
		jobTimeout = lease
	}

	jobCtx, cancel := context.WithTimeout(ctx, jobTimeout)
	defer cancel()

	var result *workerpb.PublishResultRequest
	switch job.GetJobType() {
	case workerpb.JobType_JOB_TYPE_DELETE_BLOB:
		result = p.handleDeleteBlob(jobCtx, job)
	case workerpb.JobType_JOB_TYPE_PROCESS_SNAPSHOT:
		result = p.handleProcessSnapshot(jobCtx, job)
	default:
		result = &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: fmt.Sprintf("unsupported job type: %s", job.GetJobType().String()),
		}
	}

	publishCtx, publishCancel := context.WithTimeout(ctx, 30*time.Second)
	defer publishCancel()

	_, err := p.jobs.PublishResultWithRetry(
		publishCtx,
		result,
		p.cfg.PublishRetries,
		p.cfg.BackoffInitial,
		p.cfg.BackoffMax,
	)
	return err
}

func (p *Pipeline) handleDeleteBlob(ctx context.Context, job *workerpb.FetchJobResponse) *workerpb.PublishResultRequest {
	if job.GetDeleteUrl() == "" {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: "delete_url is empty",
		}
	}

	if err := p.blobs.DeleteObject(ctx, job.GetDeleteUrl()); err != nil {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: err.Error(),
		}
	}

	return &workerpb.PublishResultRequest{
		JobId:   job.GetJobId(),
		Success: true,
	}
}

func (p *Pipeline) handleProcessSnapshot(ctx context.Context, job *workerpb.FetchJobResponse) *workerpb.PublishResultRequest {
	if job.GetSourceDownloadUrl() == "" {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: "source_download_url is empty",
		}
	}

	jobDir, err := os.MkdirTemp(p.cfg.TempDir, fmt.Sprintf("searchive-job-%d-*", job.GetJobId()))
	if err != nil {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: fmt.Sprintf("create temp dir: %v", err),
		}
	}
	defer func() {
		_ = os.RemoveAll(jobDir)
	}()

	sourcePath := filepath.Join(jobDir, "source")
	previewPath := filepath.Join(jobDir, "preview.jpg")
	fullTextPath := filepath.Join(jobDir, "full_text.txt")

	if _, err := p.blobs.DownloadToFile(ctx, job.GetSourceDownloadUrl(), sourcePath); err != nil {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: fmt.Sprintf("download source failed: %v", err),
		}
	}

	procReq := runner.Request{
		InputPath:       sourcePath,
		FileKind:        protoFileKindToString(job.GetFileKind()),
		MimeType:        job.GetMimeType(),
		FileName:        job.GetFileName(),
		PreviewOutPath:  previewPath,
		FullTextOutPath: fullTextPath,
	}

	procResp, err := p.processor.Process(ctx, procReq)
	if err != nil {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: fmt.Sprintf("processor failed: %v", err),
		}
	}

	if procResp.Error != "" {
		return &workerpb.PublishResultRequest{
			JobId:        job.GetJobId(),
			Success:      false,
			ErrorMessage: procResp.Error,
			Sha256:       procResp.SHA256,
			ActualSize:   procResp.ActualSize,
			Warnings:     procResp.Warnings,
		}
	}

	previewUploaded := false
	if procResp.PreviewCreated && job.GetPreviewUploadUrl() != "" {
		if err := p.blobs.UploadFile(ctx, job.GetPreviewUploadUrl(), previewPath, "image/jpeg"); err != nil {
			return &workerpb.PublishResultRequest{
				JobId:        job.GetJobId(),
				Success:      false,
				ErrorMessage: fmt.Sprintf("upload preview failed: %v", err),
				Sha256:       procResp.SHA256,
				ActualSize:   procResp.ActualSize,
				Warnings:     procResp.Warnings,
			}
		}
		previewUploaded = true
	}

	fullTextUploaded := false
	fullTextContent := ""
	warnings := append([]string(nil), procResp.Warnings...)
	if procResp.FullTextCreated {
		if job.GetFullTextUploadUrl() != "" {
			if err := p.blobs.UploadFile(ctx, job.GetFullTextUploadUrl(), fullTextPath, "text/plain; charset=utf-8"); err != nil {
				return &workerpb.PublishResultRequest{
					JobId:        job.GetJobId(),
					Success:      false,
					ErrorMessage: fmt.Sprintf("upload full_text failed: %v", err),
					Sha256:       procResp.SHA256,
					ActualSize:   procResp.ActualSize,
					Warnings:     warnings,
				}
			}
			fullTextUploaded = true
		}

		textStr, readErr := readBoundedUTF8(fullTextPath, p.cfg.MaxFullTextBytes)
		if readErr != nil {
			warnings = append(warnings, fmt.Sprintf("read full_text warning: %v", readErr))
		} else {
			fullTextContent = textStr
		}
	}

	pub := &workerpb.PublishResultRequest{
		JobId:            job.GetJobId(),
		Success:          true,
		Sha256:           procResp.SHA256,
		ActualSize:       procResp.ActualSize,
		PreviewUploaded:  previewUploaded,
		FullTextUploaded: fullTextUploaded,
		SnippetText:      procResp.SnippetText,
		FullText:         fullTextContent,
		AutoTags:         procResp.AutoTags,
		Warnings:         warnings,
	}

	if procResp.Exif.TakenAt != nil && *procResp.Exif.TakenAt != "" {
		parsed, parseErr := parseExifTime(*procResp.Exif.TakenAt)
		if parseErr != nil {
			pub.Warnings = append(pub.Warnings, fmt.Sprintf("parse taken_at warning: %v", parseErr))
		} else {
			pub.TakenAt = timestamppb.New(parsed)
		}
	}
	if procResp.Exif.CameraModel != nil && *procResp.Exif.CameraModel != "" {
		model := *procResp.Exif.CameraModel
		pub.CameraModel = &model
	}
	if procResp.Exif.Latitude != nil {
		lat := *procResp.Exif.Latitude
		pub.Latitude = &lat
	}
	if procResp.Exif.Longitude != nil {
		lon := *procResp.Exif.Longitude
		pub.Longitude = &lon
	}

	return pub
}

func protoFileKindToString(kind workerpb.FileKind) string {
	switch kind {
	case workerpb.FileKind_FILE_KIND_DOCUMENT:
		return "document"
	case workerpb.FileKind_FILE_KIND_IMAGE:
		return "image"
	case workerpb.FileKind_FILE_KIND_OTHER:
		return "other"
	default:
		return ""
	}
}

func parseExifTime(raw string) (time.Time, error) {
	layouts := []string{
		time.RFC3339,
		"2006-01-02T15:04:05",
		"2006:01:02 15:04:05",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, raw); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, errors.New("unsupported timestamp format")
}

func readBoundedUTF8(path string, limit int) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer func() {
		_ = file.Close()
	}()

	if limit <= 0 {
		limit = 1024 * 1024
	}
	data, err := io.ReadAll(io.LimitReader(file, int64(limit)))
	if err != nil {
		return "", err
	}
	for len(data) > 0 && !utf8.Valid(data) {
		data = data[:len(data)-1]
	}
	return string(data), nil
}
