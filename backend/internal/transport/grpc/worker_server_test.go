package grpc_test

import (
	"context"
	"net"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/types/known/timestamppb"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	grpctransport "github.com/RinatGazizullin/searchive/backend/internal/transport/grpc"
	workerpb "github.com/RinatGazizullin/searchive/gen/go/worker/v1"
)

type grpcTestTxManager struct{}

func (grpcTestTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}

type grpcTestSigner struct{}

func (grpcTestSigner) PresignUpload(_ context.Context, key string, _ int64, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{URL: "https://s3.local/put/" + key, ExpiresAt: time.Now().Add(ttl)}, nil
}

func (grpcTestSigner) PresignDownload(_ context.Context, key string, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{URL: "https://s3.local/get/" + key, ExpiresAt: time.Now().Add(ttl)}, nil
}

func (grpcTestSigner) PresignDelete(_ context.Context, key string, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{URL: "https://s3.local/del/" + key, ExpiresAt: time.Now().Add(ttl)}, nil
}

type grpcTestRepo struct {
	mu          sync.Mutex
	jobs        map[int64]domainindexing.ProcessingJob
	queue       []domainindexing.AcquiredJob
	snapshots   map[int64]domainindexing.SnapshotInfo
	blobs       map[int64]domainindexing.BlobInfo
	contents    map[int64]domainindexing.FileContent
	switched    map[int64]int64
	deletedBlob []int64
}

func newGRPCTestRepo() *grpcTestRepo {
	return &grpcTestRepo{
		jobs:      make(map[int64]domainindexing.ProcessingJob),
		snapshots: make(map[int64]domainindexing.SnapshotInfo),
		blobs:     make(map[int64]domainindexing.BlobInfo),
		contents:  make(map[int64]domainindexing.FileContent),
		switched:  make(map[int64]int64),
	}
}

func (r *grpcTestRepo) enqueue(j domainindexing.AcquiredJob) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.queue = append(r.queue, j)
}

func (r *grpcTestRepo) AcquireNextProcessingJob(_ context.Context, _ time.Duration) (domainindexing.AcquiredJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.queue) == 0 {
		return domainindexing.AcquiredJob{}, shared.ErrNotFound
	}
	next := r.queue[0]
	r.queue = r.queue[1:]
	if job, ok := r.jobs[next.JobID]; ok {
		job.Status = domainindexing.JobStatusAcquired
		job.Attempts++
		r.jobs[next.JobID] = job
	}
	return next, nil
}

func (r *grpcTestRepo) GetProcessingJobByID(_ context.Context, id int64) (domainindexing.ProcessingJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[id]
	if !ok {
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	return j, nil
}

func (r *grpcTestRepo) CompleteProcessingJob(_ context.Context, id int64) (domainindexing.ProcessingJob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[id]
	if !ok || j.Status != domainindexing.JobStatusAcquired {
		return domainindexing.ProcessingJob{}, shared.ErrNotFound
	}
	j.Status = domainindexing.JobStatusDone
	r.jobs[id] = j
	return j, nil
}

func (r *grpcTestRepo) FailProcessingJob(_ context.Context, id int64, errMsg string) (domainindexing.JobStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	j, ok := r.jobs[id]
	if !ok {
		return "", shared.ErrNotFound
	}
	msg := errMsg
	j.ErrorMessage = &msg
	if j.Attempts < j.MaxAttempts {
		j.Status = domainindexing.JobStatusPending
	} else {
		j.Status = domainindexing.JobStatusFailed
	}
	r.jobs[id] = j
	return j.Status, nil
}

func (r *grpcTestRepo) ListProcessingJobs(_ context.Context, _ domainindexing.JobFilter) ([]domainindexing.ProcessingJob, error) {
	return nil, nil
}

func (r *grpcTestRepo) RetryProcessingJob(_ context.Context, _ int64) (domainindexing.ProcessingJob, error) {
	return domainindexing.ProcessingJob{}, shared.ErrNotFound
}

func (r *grpcTestRepo) GetFileNodeInfo(_ context.Context, _ int64) (domainindexing.FileNodeInfo, error) {
	return domainindexing.FileNodeInfo{}, shared.ErrNotFound
}

func (r *grpcTestRepo) GetSnapshotInfo(_ context.Context, snapshotID int64) (domainindexing.SnapshotInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.snapshots[snapshotID]
	if !ok {
		return domainindexing.SnapshotInfo{}, shared.ErrNotFound
	}
	return s, nil
}

func (r *grpcTestRepo) GetLatestSnapshotByFileID(_ context.Context, _ int64) (domainindexing.SnapshotInfo, error) {
	return domainindexing.SnapshotInfo{}, shared.ErrNotFound
}

func (r *grpcTestRepo) UpdateSnapshotArtifacts(_ context.Context, _ int64, _, _ *string) error {
	return nil
}

func (r *grpcTestRepo) UpdateBlobHashAndSize(_ context.Context, blobID int64, hash string, size int64) (domainindexing.BlobInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b := r.blobs[blobID]
	h := hash
	b.ID = blobID
	b.Hash = &h
	b.Size = size
	r.blobs[blobID] = b
	return b, nil
}

func (r *grpcTestRepo) FindDuplicateBlobByOwnerAndHash(_ context.Context, ownerID int64, hash string, size int64, excludeBlobID int64) (domainindexing.BlobInfo, error) {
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

func (r *grpcTestRepo) SwitchSnapshotBlob(_ context.Context, snapshotID, newBlobID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.switched[snapshotID] = newBlobID
	return nil
}

func (r *grpcTestRepo) DeleteBlobByID(_ context.Context, blobID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.deletedBlob = append(r.deletedBlob, blobID)
	return nil
}

func (r *grpcTestRepo) GetFileContentBySnapshotID(_ context.Context, snapshotID int64) (domainindexing.FileContent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fc, ok := r.contents[snapshotID]
	if !ok {
		return domainindexing.FileContent{}, shared.ErrNotFound
	}
	return fc, nil
}

func (r *grpcTestRepo) UpsertFileContent(_ context.Context, p domainindexing.UpsertFileContentParams) (domainindexing.FileContent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	fc := domainindexing.FileContent{
		ID:          p.SnapshotID,
		SnapshotID:  p.SnapshotID,
		SnippetText: p.SnippetText,
		AutoTags:    p.AutoTags,
		TakenAt:     p.TakenAt,
		CameraModel: p.CameraModel,
		Latitude:    p.Latitude,
		Longitude:   p.Longitude,
	}
	r.contents[p.SnapshotID] = fc
	return fc, nil
}

func (r *grpcTestRepo) SearchAccessibleFiles(_ context.Context, _ domainindexing.SearchQuery) ([]domainindexing.SearchResult, error) {
	return nil, nil
}

func startBufconnServer(t *testing.T, svc grpctransport.WorkerService, token string) (workerpb.ContentWorkerServiceClient, func()) {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	srv := grpctransport.NewGRPCServer(svc, token)
	go func() {
		_ = srv.Serve(lis)
	}()

	conn, err := grpc.NewClient(
		"passthrough:///bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		srv.Stop()
		_ = lis.Close()
		t.Fatalf("dial bufconn: %v", err)
	}

	cleanup := func() {
		_ = conn.Close()
		srv.GracefulStop()
		_ = lis.Close()
	}
	return workerpb.NewContentWorkerServiceClient(conn), cleanup
}

func TestWorkerAuthInterceptorSEC5(t *testing.T) {
	repo := newGRPCTestRepo()
	svc := appindexing.NewWorkerService(repo, grpcTestTxManager{}, grpcTestSigner{}, nil, nil, appindexing.WorkerServiceOptions{})
	client, cleanup := startBufconnServer(t, svc, "super-secret-token")
	defer cleanup()

	cases := []struct {
		name string
		ctx  context.Context
	}{
		{name: "no_metadata", ctx: context.Background()},
		{name: "empty_auth", ctx: metadata.NewOutgoingContext(context.Background(), metadata.Pairs("other", "x"))},
		{name: "wrong_scheme", ctx: metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Basic super-secret-token"))},
		{name: "wrong_token", ctx: metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer wrong"))},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := client.FetchJob(tc.ctx, &workerpb.FetchJobRequest{WorkerId: "w1"})
			if status.Code(err) != codes.Unauthenticated {
				t.Fatalf("expected Unauthenticated, got %v", err)
			}
		})
	}

	validCtx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer super-secret-token"))
	resp, err := client.FetchJob(validCtx, &workerpb.FetchJobRequest{WorkerId: "w1", WaitSeconds: 0})
	if err != nil {
		t.Fatalf("expected authorized FetchJob to succeed, got %v", err)
	}
	if resp.GetHasJob() {
		t.Fatal("expected empty queue")
	}
}

func TestWorkerAuthInterceptorRejectsEmptyServerToken(t *testing.T) {
	repo := newGRPCTestRepo()
	svc := appindexing.NewWorkerService(repo, grpcTestTxManager{}, grpcTestSigner{}, nil, nil, appindexing.WorkerServiceOptions{})
	client, cleanup := startBufconnServer(t, svc, "")
	defer cleanup()

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer "))
	_, err := client.FetchJob(ctx, &workerpb.FetchJobRequest{WorkerId: "w1"})
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated when server token empty, got %v", err)
	}
}

func TestGRPCFetchJobLongPollAndPublishResultPipeline(t *testing.T) {
	repo := newGRPCTestRepo()
	notifier := appindexing.NewNotifier()
	hash := strings.Repeat("cd", 32)
	snapID := int64(300)
	blobID := int64(30)
	mime := "image/jpeg"

	repo.blobs[29] = domainindexing.BlobInfo{
		ID:       29,
		OwnerID:  5,
		Size:     512,
		Hash:     &hash,
		RefCount: 1,
	}
	repo.blobs[30] = domainindexing.BlobInfo{
		ID:       30,
		OwnerID:  5,
		Size:     512,
		RefCount: 1,
	}
	repo.snapshots[snapID] = domainindexing.SnapshotInfo{
		SnapshotID:    snapID,
		FileID:        15,
		ProjectID:     2,
		FileName:      "scan.jpg",
		FileKind:      domainindexing.FileKindImage,
		MimeType:      &mime,
		BlobID:        blobID,
		BlobOwnerID:   5,
		BlobObjectKey: "blobs/scan30",
		BlobSize:      512,
		Version:       1,
	}
	repo.jobs[10] = domainindexing.ProcessingJob{
		ID:          10,
		JobType:     domainindexing.JobTypeProcessSnapshot,
		SnapshotID:  &snapID,
		BlobID:      &blobID,
		Status:      domainindexing.JobStatusPending,
		MaxAttempts: 5,
	}

	svc := appindexing.NewWorkerService(repo, grpcTestTxManager{}, grpcTestSigner{}, notifier, nil, appindexing.WorkerServiceOptions{
		LeaseTTL:     5 * time.Minute,
		PollInterval: 5 * time.Second,
	})
	client, cleanup := startBufconnServer(t, svc, "worker-tok")
	defer cleanup()

	ctx := metadata.NewOutgoingContext(context.Background(), metadata.Pairs("authorization", "Bearer worker-tok"))

	go func() {
		time.Sleep(40 * time.Millisecond)
		repo.enqueue(domainindexing.AcquiredJob{
			JobID:      10,
			JobType:    domainindexing.JobTypeProcessSnapshot,
			SnapshotID: &snapID,
			BlobID:     &blobID,
			ObjectKey:  "blobs/scan30",
		})
		notifier.Notify()
	}()

	jobResp, err := client.FetchJob(ctx, &workerpb.FetchJobRequest{WorkerId: "worker-1", WaitSeconds: 5})
	if err != nil {
		t.Fatalf("FetchJob: %v", err)
	}
	if !jobResp.GetHasJob() || jobResp.GetJobId() != 10 || jobResp.GetJobType() != workerpb.JobType_JOB_TYPE_PROCESS_SNAPSHOT ||
		jobResp.GetFileKind() != workerpb.FileKind_FILE_KIND_IMAGE || jobResp.GetExpectedSize() != 512 || jobResp.GetFileName() != "scan.jpg" {
		t.Fatalf("unexpected FetchJobResponse: %+v", jobResp)
	}

	cam := "Nikon Z8"
	lat := 55.75
	lon := 37.61
	pubResp, err := client.PublishResult(ctx, &workerpb.PublishResultRequest{
		JobId:            10,
		Success:          true,
		Sha256:           hash,
		ActualSize:       512,
		PreviewUploaded:  true,
		FullTextUploaded: true,
		SnippetText:      "Detected text",
		FullText:         "Detected text full",
		AutoTags:         []string{"document", "scan"},
		TakenAt:          timestamppb.New(time.Date(2026, 3, 10, 12, 0, 0, 0, time.UTC)),
		CameraModel:      &cam,
		Latitude:         &lat,
		Longitude:        &lon,
	})
	if err != nil {
		t.Fatalf("PublishResult: %v", err)
	}
	if !pubResp.GetAccepted() || !pubResp.GetDeduplicated() {
		t.Fatalf("expected accepted+deduplicated, got %+v", pubResp)
	}

	idempResp, err := client.PublishResult(ctx, &workerpb.PublishResultRequest{
		JobId:   10,
		Success: true,
	})
	if err != nil || !idempResp.GetAccepted() {
		t.Fatalf("expected idempotent retry acceptance, got %+v, %v", idempResp, err)
	}

	_, err = client.PublishResult(ctx, &workerpb.PublishResultRequest{JobId: 999, Success: true})
	if status.Code(err) != codes.NotFound {
		t.Fatalf("expected NotFound for missing job, got %v", err)
	}
}

func TestMapDomainErrorCodes(t *testing.T) {
	cases := []struct {
		err  error
		code codes.Code
	}{
		{err: shared.ErrValidation, code: codes.InvalidArgument},
		{err: shared.ErrUnauthorized, code: codes.Unauthenticated},
		{err: shared.ErrForbidden, code: codes.PermissionDenied},
		{err: shared.ErrNotFound, code: codes.NotFound},
		{err: shared.ErrConflict, code: codes.AlreadyExists},
		{err: shared.ErrInvalidTransition, code: codes.FailedPrecondition},
		{err: shared.ErrQuotaExceeded, code: codes.ResourceExhausted},
		{err: shared.ErrStorageUnavailable, code: codes.Unavailable},
		{err: context.Canceled, code: codes.Canceled},
		{err: context.DeadlineExceeded, code: codes.DeadlineExceeded},
	}

	for _, tc := range cases {
		if got := status.Code(grpctransport.MapDomainError(tc.err)); got != tc.code {
			t.Fatalf("for %v expected %s, got %s", tc.err, tc.code, got)
		}
	}
}
