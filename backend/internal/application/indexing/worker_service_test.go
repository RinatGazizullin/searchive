package indexing_test

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type stubTxManager struct{}

func (stubTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type stubObjectSigner struct {
	mu           sync.Mutex
	failDownload bool
	failUpload   bool
	failDelete   bool
}

func (s *stubObjectSigner) PresignUpload(_ context.Context, objectKey string, _ int64, ttl time.Duration) (application.PresignedURL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failUpload {
		return application.PresignedURL{}, shared.ErrStorageUnavailable
	}
	return application.PresignedURL{
		URL:       "https://minio.local/put/" + objectKey,
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

func (s *stubObjectSigner) PresignDownload(_ context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failDownload {
		return application.PresignedURL{}, shared.ErrStorageUnavailable
	}
	return application.PresignedURL{
		URL:       "https://minio.local/get/" + objectKey,
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

func (s *stubObjectSigner) PresignDelete(_ context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failDelete {
		return application.PresignedURL{}, shared.ErrStorageUnavailable
	}
	return application.PresignedURL{
		URL:       "https://minio.local/del/" + objectKey,
		ExpiresAt: time.Now().Add(ttl),
	}, nil
}

type stubActivityRecorder struct {
	mu     sync.Mutex
	events []application.ActivityEvent
}

func (r *stubActivityRecorder) Record(_ context.Context, event application.ActivityEvent) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
	return nil
}

type fakeIndexingRepo struct {
	mu                     sync.Mutex
	jobs                   map[int64]domainindexing.ProcessingJob
	acquireQueue           []domainindexing.AcquiredJob
	snapshots              map[int64]domainindexing.SnapshotInfo
	latestSnapshots        map[int64]domainindexing.SnapshotInfo
	fileNodes              map[int64]domainindexing.FileNodeInfo
	blobs                  map[int64]domainindexing.BlobInfo
	contents               map[int64]domainindexing.FileContent
	searchResults          []domainindexing.SearchResult
	lastSearchQuery        domainindexing.SearchQuery
	lastUpsertContent      domainindexing.UpsertFileContentParams
	switchedSnapshotBlobs  map[int64]int64
	deletedBlobIDs         []int64
	failedJobs             map[int64]string
	updatedArtifacts       map[int64][2]*string
	completeConflictAsDone bool
}

func newFakeIndexingRepo() *fakeIndexingRepo {
	return &fakeIndexingRepo{
		jobs:                  make(map[int64]domainindexing.ProcessingJob),
		snapshots:             make(map[int64]domainindexing.SnapshotInfo),
		latestSnapshots:       make(map[int64]domainindexing.SnapshotInfo),
		fileNodes:             make(map[int64]domainindexing.FileNodeInfo),
		blobs:                 make(map[int64]domainindexing.BlobInfo),
		contents:              make(map[int64]domainindexing.FileContent),
		switchedSnapshotBlobs: make(map[int64]int64),
		failedJobs:            make(map[int64]string),
		updatedArtifacts:      make(map[int64][2]*string),
	}
}

func (r *fakeIndexingRepo) enqueue(job domainindexing.AcquiredJob) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.acquireQueue = append(r.acquireQueue, job)
}

func (r *fakeIndexingRepo) AcquireNextProcessingJob(_ context.Context, _ time.Duration) (domainindexing.AcquiredJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.acquireQueue) == 0 {
		return domainindexing.AcquiredJob{}, shared.ErrNotFound
	}
	next := r.acquireQueue[0]
	r.acquireQueue = r.acquireQueue[1:]
	if j, ok := r.jobs[next.JobID]; ok {
		j.Status = domainindexing.JobStatusAcquired
		j.Attempts++
		r.jobs[next.JobID] = j
	}
	return next, nil
}

func (r *fakeIndexingRepo) GetProcessingJobByID(_ context.Context, id int64) (domainindexing.ProcessingJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job, ok := r.jobs[id]
	if !ok {
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	return job, nil
}

func (r *fakeIndexingRepo) CompleteProcessingJob(_ context.Context, id int64) (domainindexing.ProcessingJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job, ok := r.jobs[id]
	if !ok {
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	if r.completeConflictAsDone {
		job.Status = domainindexing.JobStatusDone
		r.jobs[id] = job
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	if job.Status != domainindexing.JobStatusAcquired {
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	job.Status = domainindexing.JobStatusDone
	job.ErrorMessage = nil
	r.jobs[id] = job
	return job, nil
}

func (r *fakeIndexingRepo) FailProcessingJob(_ context.Context, id int64, errorMessage string) (domainindexing.JobStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job, ok := r.jobs[id]
	if !ok {
		return "", shared.ErrNotFound
	}
	msg := errorMessage
	job.ErrorMessage = &msg
	if job.Attempts < job.MaxAttempts {
		job.Status = domainindexing.JobStatusPending
	} else {
		job.Status = domainindexing.JobStatusFailed
	}
	r.jobs[id] = job
	r.failedJobs[id] = errorMessage
	return job.Status, nil
}

func (r *fakeIndexingRepo) ListProcessingJobs(_ context.Context, filter domainindexing.JobFilter) ([]domainindexing.ProcessingJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []domainindexing.ProcessingJob
	for _, job := range r.jobs {
		if filter.Status != nil && job.Status != *filter.Status {
			continue
		}
		if filter.JobType != nil && job.JobType != *filter.JobType {
			continue
		}
		out = append(out, job)
	}
	return out, nil
}

func (r *fakeIndexingRepo) RetryProcessingJob(_ context.Context, id int64) (domainindexing.ProcessingJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	job, ok := r.jobs[id]
	if !ok || job.Status != domainindexing.JobStatusFailed {
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	job.Status = domainindexing.JobStatusPending
	job.Attempts = 0
	job.ErrorMessage = nil
	r.jobs[id] = job
	return job, nil
}

func (r *fakeIndexingRepo) GetFileNodeInfo(_ context.Context, fileID int64) (domainindexing.FileNodeInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	node, ok := r.fileNodes[fileID]
	if !ok {
		return domainindexing.FileNodeInfo{}, shared.ErrNotFound
	}
	return node, nil
}

func (r *fakeIndexingRepo) GetSnapshotInfo(_ context.Context, snapshotID int64) (domainindexing.SnapshotInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	snap, ok := r.snapshots[snapshotID]
	if !ok {
		return domainindexing.SnapshotInfo{}, shared.ErrNotFound
	}
	return snap, nil
}

func (r *fakeIndexingRepo) GetLatestSnapshotByFileID(_ context.Context, fileID int64) (domainindexing.SnapshotInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	snap, ok := r.latestSnapshots[fileID]
	if !ok {
		return domainindexing.SnapshotInfo{}, shared.ErrNotFound
	}
	return snap, nil
}

func (r *fakeIndexingRepo) UpdateSnapshotArtifacts(_ context.Context, snapshotID int64, previewKey, fullTextKey *string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.updatedArtifacts[snapshotID] = [2]*string{previewKey, fullTextKey}
	if snap, ok := r.snapshots[snapshotID]; ok {
		if previewKey != nil {
			snap.PreviewObjectKey = previewKey
		}
		if fullTextKey != nil {
			snap.FullTextObjectKey = fullTextKey
		}
		r.snapshots[snapshotID] = snap
	}
	return nil
}

func (r *fakeIndexingRepo) UpdateBlobHashAndSize(_ context.Context, blobID int64, hash string, size int64) (domainindexing.BlobInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b := r.blobs[blobID]
	b.ID = blobID
	h := hash
	b.Hash = &h
	b.Size = size
	r.blobs[blobID] = b
	return b, nil
}

func (r *fakeIndexingRepo) FindDuplicateBlobByOwnerAndHash(_ context.Context, ownerID int64, hash string, size int64, excludeBlobID int64) (domainindexing.BlobInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, b := range r.blobs {
		if b.ID == excludeBlobID {
			continue
		}
		if b.OwnerID == ownerID && b.Hash != nil && *b.Hash == hash && b.Size == size && b.RefCount > 0 {
			return b, nil
		}
	}
	return domainindexing.BlobInfo{}, shared.ErrNotFound
}

func (r *fakeIndexingRepo) SwitchSnapshotBlob(_ context.Context, snapshotID, newBlobID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.switchedSnapshotBlobs[snapshotID] = newBlobID
	return nil
}

func (r *fakeIndexingRepo) DeleteBlobByID(_ context.Context, blobID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deletedBlobIDs = append(r.deletedBlobIDs, blobID)
	delete(r.blobs, blobID)
	return nil
}

func (r *fakeIndexingRepo) GetFileContentBySnapshotID(_ context.Context, snapshotID int64) (domainindexing.FileContent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fc, ok := r.contents[snapshotID]
	if !ok {
		return domainindexing.FileContent{}, shared.ErrNotFound
	}
	return fc, nil
}

func (r *fakeIndexingRepo) UpsertFileContent(_ context.Context, params domainindexing.UpsertFileContentParams) (domainindexing.FileContent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastUpsertContent = params
	fc := domainindexing.FileContent{
		ID:          params.SnapshotID,
		SnapshotID:  params.SnapshotID,
		SnippetText: params.SnippetText,
		AutoTags:    params.AutoTags,
		TakenAt:     params.TakenAt,
		CameraModel: params.CameraModel,
		Latitude:    params.Latitude,
		Longitude:   params.Longitude,
		CreatedAt:   time.Now(),
	}
	r.contents[params.SnapshotID] = fc
	return fc, nil
}

func (r *fakeIndexingRepo) SearchAccessibleFiles(_ context.Context, query domainindexing.SearchQuery) ([]domainindexing.SearchResult, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.lastSearchQuery = query
	out := make([]domainindexing.SearchResult, len(r.searchResults))
	copy(out, r.searchResults)
	return out, nil
}

func int64Ptr(v int64) *int64       { return &v }
func strPtr(v string) *string       { return &v }
func float64Ptr(v float64) *float64 { return &v }

func TestFetchNextJobProcessSnapshotAndDeleteBlob(t *testing.T) {
	repo := newFakeIndexingRepo()
	signer := &stubObjectSigner{}
	notifier := appindexing.NewNotifier()

	repo.snapshots[100] = domainindexing.SnapshotInfo{
		SnapshotID:    100,
		FileID:        10,
		ProjectID:     1,
		FileName:      "report.pdf",
		FileKind:      domainindexing.FileKindDocument,
		MimeType:      strPtr("application/pdf"),
		BlobID:        50,
		BlobOwnerID:   7,
		BlobObjectKey: "blobs/abc123",
		BlobSize:      4096,
		Version:       1,
	}
	repo.enqueue(domainindexing.AcquiredJob{
		JobID:      1,
		JobType:    domainindexing.JobTypeProcessSnapshot,
		SnapshotID: int64Ptr(100),
		BlobID:     int64Ptr(50),
		ObjectKey:  "blobs/abc123",
		FileID:     int64Ptr(10),
	})
	repo.enqueue(domainindexing.AcquiredJob{
		JobID:     2,
		JobType:   domainindexing.JobTypeDeleteBlob,
		BlobID:    int64Ptr(51),
		ObjectKey: "blobs/old999",
	})

	svc := appindexing.NewWorkerService(repo, stubTxManager{}, signer, notifier, nil, appindexing.WorkerServiceOptions{
		LeaseTTL:     5 * time.Minute,
		PollInterval: 50 * time.Millisecond,
	})

	res1, err := svc.FetchNextJob(context.Background(), appindexing.FetchJobInput{WorkerID: "w1", WaitSeconds: 0})
	if err != nil {
		t.Fatalf("FetchNextJob process_snapshot: %v", err)
	}
	if !res1.HasJob || res1.JobID != 1 || res1.JobType != domainindexing.JobTypeProcessSnapshot {
		t.Fatalf("unexpected res1: %+v", res1)
	}
	if res1.SourceDownloadURL != "https://minio.local/get/blobs/abc123" ||
		res1.PreviewUploadURL != "https://minio.local/put/previews/snapshot_100.jpg" ||
		res1.FullTextUploadURL != "https://minio.local/put/fulltext/snapshot_100.txt" ||
		res1.ExpectedSize != 4096 || res1.FileName != "report.pdf" || res1.MimeType != "application/pdf" ||
		res1.LeaseSeconds != 300 {
		t.Fatalf("unexpected presigned urls or metadata: %+v", res1)
	}

	res2, err := svc.FetchNextJob(context.Background(), appindexing.FetchJobInput{WorkerID: "w1", WaitSeconds: 0})
	if err != nil {
		t.Fatalf("FetchNextJob delete_blob: %v", err)
	}
	if !res2.HasJob || res2.JobID != 2 || res2.JobType != domainindexing.JobTypeDeleteBlob || res2.DeleteURL != "https://minio.local/del/blobs/old999" {
		t.Fatalf("unexpected res2: %+v", res2)
	}

	res3, err := svc.FetchNextJob(context.Background(), appindexing.FetchJobInput{WorkerID: "w1", WaitSeconds: 0})
	if err != nil {
		t.Fatalf("FetchNextJob empty: %v", err)
	}
	if res3.HasJob {
		t.Fatalf("expected no job, got %+v", res3)
	}
}

func TestFetchNextJobLongPollingWakeup(t *testing.T) {
	repo := newFakeIndexingRepo()
	signer := &stubObjectSigner{}
	notifier := appindexing.NewNotifier()

	svc := appindexing.NewWorkerService(repo, stubTxManager{}, signer, notifier, nil, appindexing.WorkerServiceOptions{
		PollInterval: 2 * time.Second,
	})

	go func() {
		time.Sleep(40 * time.Millisecond)
		repo.enqueue(domainindexing.AcquiredJob{
			JobID:     9,
			JobType:   domainindexing.JobTypeDeleteBlob,
			ObjectKey: "blobs/woken",
		})
		notifier.Notify()
	}()

	start := time.Now()
	res, err := svc.FetchNextJob(context.Background(), appindexing.FetchJobInput{WorkerID: "w1", WaitSeconds: 5})
	elapsed := time.Since(start)
	if err != nil {
		t.Fatalf("FetchNextJob wakeup: %v", err)
	}
	if !res.HasJob || res.JobID != 9 {
		t.Fatalf("expected job 9, got %+v", res)
	}
	if elapsed > time.Second {
		t.Fatalf("expected fast notifier wakeup, took %v", elapsed)
	}
}

func TestFetchNextJobFallbackTickerAndContextCancel(t *testing.T) {
	repo := newFakeIndexingRepo()
	signer := &stubObjectSigner{}
	svc := appindexing.NewWorkerService(repo, stubTxManager{}, signer, nil, nil, appindexing.WorkerServiceOptions{
		PollInterval: 20 * time.Millisecond,
	})

	go func() {
		time.Sleep(35 * time.Millisecond)
		repo.enqueue(domainindexing.AcquiredJob{
			JobID:     12,
			JobType:   domainindexing.JobTypeDeleteBlob,
			ObjectKey: "blobs/polled",
		})
	}()

	res, err := svc.FetchNextJob(context.Background(), appindexing.FetchJobInput{WorkerID: "w1", WaitSeconds: 5})
	if err != nil {
		t.Fatalf("FetchNextJob fallback poll: %v", err)
	}
	if !res.HasJob || res.JobID != 12 {
		t.Fatalf("expected job 12 via fallback ticker, got %+v", res)
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	_, err = svc.FetchNextJob(ctx, appindexing.FetchJobInput{WorkerID: "w1", WaitSeconds: 30})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected context.DeadlineExceeded, got %v", err)
	}
}

func TestFetchNextJobFailsJobWhenSignerUnavailable(t *testing.T) {
	repo := newFakeIndexingRepo()
	repo.jobs[11] = domainindexing.ProcessingJob{
		ID:          11,
		JobType:     domainindexing.JobTypeDeleteBlob,
		Status:      domainindexing.JobStatusPending,
		MaxAttempts: 5,
	}
	repo.enqueue(domainindexing.AcquiredJob{
		JobID:     11,
		JobType:   domainindexing.JobTypeDeleteBlob,
		ObjectKey: "blobs/err",
	})
	signer := &stubObjectSigner{failDelete: true}

	svc := appindexing.NewWorkerService(repo, stubTxManager{}, signer, nil, nil, appindexing.WorkerServiceOptions{})
	_, err := svc.FetchNextJob(context.Background(), appindexing.FetchJobInput{WorkerID: "w1"})
	if !errors.Is(err, shared.ErrStorageUnavailable) {
		t.Fatalf("expected ErrStorageUnavailable, got %v", err)
	}
	if repo.jobs[11].Status != domainindexing.JobStatusPending {
		t.Fatalf("expected job to be returned to pending on signer error, got %s", repo.jobs[11].Status)
	}
}

func TestPublishResultProcessSnapshotWithDeduplicationAndNotification(t *testing.T) {
	repo := newFakeIndexingRepo()
	activity := &stubActivityRecorder{}
	notifier := appindexing.NewNotifier()
	notifyCh, unsub := notifier.Subscribe()
	defer unsub()

	hash := strings.Repeat("ab", 32)
	repo.blobs[40] = domainindexing.BlobInfo{
		ID:       40,
		OwnerID:  7,
		Size:     1024,
		Hash:     strPtr(hash),
		RefCount: 2,
	}
	repo.blobs[50] = domainindexing.BlobInfo{
		ID:       50,
		OwnerID:  7,
		Size:     1024,
		RefCount: 1,
	}
	repo.snapshots[100] = domainindexing.SnapshotInfo{
		SnapshotID:    100,
		FileID:        10,
		ProjectID:     1,
		FileName:      "photo.jpg",
		FileKind:      domainindexing.FileKindImage,
		BlobID:        50,
		BlobOwnerID:   7,
		BlobObjectKey: "blobs/new",
		BlobSize:      1024,
		Version:       2,
		ModifiedBy:    int64Ptr(99),
	}
	repo.jobs[1] = domainindexing.ProcessingJob{
		ID:          1,
		JobType:     domainindexing.JobTypeProcessSnapshot,
		SnapshotID:  int64Ptr(100),
		BlobID:      int64Ptr(50),
		Status:      domainindexing.JobStatusAcquired,
		Attempts:    1,
		MaxAttempts: 5,
	}

	svc := appindexing.NewWorkerService(repo, stubTxManager{}, &stubObjectSigner{}, notifier, activity, appindexing.WorkerServiceOptions{})

	taken := time.Date(2026, 5, 1, 10, 0, 0, 0, time.UTC)
	longSnippet := strings.Repeat("Ж", 2500)
	out, err := svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:            1,
		Success:          true,
		SHA256:           strings.ToUpper(hash),
		ActualSize:       1024,
		PreviewUploaded:  true,
		FullTextUploaded: true,
		SnippetText:      longSnippet,
		FullText:         "full extracted content",
		AutoTags:         []string{"laptop", " laptop ", "", "desk"},
		TakenAt:          &taken,
		CameraModel:      strPtr("  Canon R6  "),
		Latitude:         float64Ptr(59.93),
		Longitude:        float64Ptr(999.0),
	})
	if err != nil {
		t.Fatalf("PublishResult: %v", err)
	}
	if !out.Accepted || !out.Deduplicated {
		t.Fatalf("expected accepted+deduplicated, got %+v", out)
	}
	if repo.switchedSnapshotBlobs[100] != 40 {
		t.Fatalf("expected snapshot 100 switched to blob 40, got %d", repo.switchedSnapshotBlobs[100])
	}
	if repo.jobs[1].Status != domainindexing.JobStatusDone {
		t.Fatalf("expected job status done, got %s", repo.jobs[1].Status)
	}
	if repo.lastUpsertContent.SnippetText == nil || len(*repo.lastUpsertContent.SnippetText) > domainindexing.MaxSnippetBytes {
		t.Fatalf("expected truncated snippet <= %d bytes", domainindexing.MaxSnippetBytes)
	}
	if len(repo.lastUpsertContent.AutoTags) != 2 || repo.lastUpsertContent.AutoTags[0] != "laptop" || repo.lastUpsertContent.AutoTags[1] != "desk" {
		t.Fatalf("unexpected normalized auto_tags: %v", repo.lastUpsertContent.AutoTags)
	}
	if repo.lastUpsertContent.Latitude == nil || *repo.lastUpsertContent.Latitude != 59.93 || repo.lastUpsertContent.Longitude != nil {
		t.Fatalf("expected valid latitude and nil out-of-range longitude")
	}
	if len(activity.events) != 1 || activity.events[0].Action != "snapshot.processed" || len(activity.events[0].TargetUserIDs) != 1 || activity.events[0].TargetUserIDs[0] != 99 {
		t.Fatalf("unexpected activity events: %+v", activity.events)
	}

	select {
	case <-notifyCh:
	case <-time.After(time.Second):
		t.Fatal("expected notifier signal for deduplicated delete_blob job")
	}

	idempOut, err := svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:   1,
		Success: true,
	})
	if err != nil {
		t.Fatalf("idempotent PublishResult: %v", err)
	}
	if !idempOut.Accepted || idempOut.Deduplicated {
		t.Fatalf("unexpected idempotent response: %+v", idempOut)
	}
	if len(activity.events) != 1 {
		t.Fatalf("idempotent retry must not duplicate activity events, got %d", len(activity.events))
	}
}

func TestPublishResultSizeMismatchAndErrorAndDeleteBlob(t *testing.T) {
	repo := newFakeIndexingRepo()
	repo.snapshots[200] = domainindexing.SnapshotInfo{
		SnapshotID:  200,
		FileID:      20,
		ProjectID:   2,
		BlobID:      60,
		BlobOwnerID: 8,
		BlobSize:    2048,
	}
	repo.jobs[2] = domainindexing.ProcessingJob{
		ID:          2,
		JobType:     domainindexing.JobTypeProcessSnapshot,
		SnapshotID:  int64Ptr(200),
		Status:      domainindexing.JobStatusAcquired,
		Attempts:    1,
		MaxAttempts: 5,
	}
	repo.jobs[3] = domainindexing.ProcessingJob{
		ID:          3,
		JobType:     domainindexing.JobTypeProcessSnapshot,
		SnapshotID:  int64Ptr(200),
		Status:      domainindexing.JobStatusAcquired,
		Attempts:    5,
		MaxAttempts: 5,
	}
	repo.jobs[4] = domainindexing.ProcessingJob{
		ID:          4,
		JobType:     domainindexing.JobTypeDeleteBlob,
		BlobID:      int64Ptr(77),
		Status:      domainindexing.JobStatusAcquired,
		Attempts:    1,
		MaxAttempts: 5,
	}
	repo.jobs[5] = domainindexing.ProcessingJob{
		ID:          5,
		JobType:     domainindexing.JobTypeDeleteBlob,
		Status:      domainindexing.JobStatusPending,
		Attempts:    1,
		MaxAttempts: 5,
	}

	svc := appindexing.NewWorkerService(repo, stubTxManager{}, &stubObjectSigner{}, nil, nil, appindexing.WorkerServiceOptions{})

	_, err := svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:      2,
		Success:    true,
		SHA256:     strings.Repeat("01", 32),
		ActualSize: 999,
	})
	if !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for size mismatch, got %v", err)
	}
	if repo.failedJobs[2] == "" {
		t.Fatal("expected size mismatch to call FailProcessingJob")
	}

	failOut, err := svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:        3,
		Success:      false,
		ErrorMessage: "corrupted pdf",
	})
	if err != nil || !failOut.Accepted {
		t.Fatalf("expected accepted failure report, got %+v, %v", failOut, err)
	}
	if repo.jobs[3].Status != domainindexing.JobStatusFailed {
		t.Fatalf("expected failed status after max attempts, got %s", repo.jobs[3].Status)
	}

	delOut, err := svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:   4,
		Success: true,
	})
	if err != nil || !delOut.Accepted {
		t.Fatalf("delete_blob PublishResult: %+v, %v", delOut, err)
	}
	if len(repo.deletedBlobIDs) != 1 || repo.deletedBlobIDs[0] != 77 {
		t.Fatalf("expected blob 77 deleted, got %v", repo.deletedBlobIDs)
	}

	_, err = svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:   5,
		Success: true,
	})
	if !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition for pending job, got %v", err)
	}
}

func TestPublishResultConcurrentCompleteRaceIsIdempotent(t *testing.T) {
	repo := newFakeIndexingRepo()
	repo.completeConflictAsDone = true
	repo.jobs[8] = domainindexing.ProcessingJob{
		ID:          8,
		JobType:     domainindexing.JobTypeDeleteBlob,
		Status:      domainindexing.JobStatusAcquired,
		Attempts:    1,
		MaxAttempts: 5,
	}

	svc := appindexing.NewWorkerService(repo, stubTxManager{}, &stubObjectSigner{}, nil, nil, appindexing.WorkerServiceOptions{})
	out, err := svc.PublishResult(context.Background(), appindexing.PublishResultInput{
		JobID:   8,
		Success: true,
	})
	if err != nil || !out.Accepted {
		t.Fatalf("expected idempotent acceptance on concurrent completion, got %+v, %v", out, err)
	}
}
