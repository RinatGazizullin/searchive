package pipeline

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	workerpb "github.com/RinatGazizullin/searchive/gen/go/worker/v1"
	"github.com/RinatGazizullin/searchive/worker/internal/client"
	"github.com/RinatGazizullin/searchive/worker/internal/config"
	"github.com/RinatGazizullin/searchive/worker/internal/runner"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type fakeProcessor struct {
	mu    sync.Mutex
	calls int
	fn    func(ctx context.Context, req runner.Request) (runner.Response, error)
}

func (f *fakeProcessor) Process(ctx context.Context, req runner.Request) (runner.Response, error) {
	f.mu.Lock()
	f.calls++
	fn := f.fn
	f.mu.Unlock()
	return fn(ctx, req)
}

func (f *fakeProcessor) Close() error {
	return nil
}

func (f *fakeProcessor) CallCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

type mockGRPCBackend struct {
	workerpb.UnimplementedContentWorkerServiceServer
	token               string
	mu                  sync.Mutex
	fetchFailuresLeft   int
	publishFailuresLeft int
	jobs                []*workerpb.FetchJobResponse
	published           []*workerpb.PublishResultRequest
	publishedNotify     chan *workerpb.PublishResultRequest
}

func (b *mockGRPCBackend) checkAuth(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}
	vals := md.Get("authorization")
	if len(vals) == 0 || vals[0] != "Bearer "+b.token {
		return status.Error(codes.Unauthenticated, "unauthorized")
	}
	return nil
}

func (b *mockGRPCBackend) FetchJob(ctx context.Context, req *workerpb.FetchJobRequest) (*workerpb.FetchJobResponse, error) {
	if err := b.checkAuth(ctx); err != nil {
		return nil, err
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.fetchFailuresLeft > 0 {
		b.fetchFailuresLeft--
		return nil, status.Error(codes.Unavailable, "backend restarting")
	}
	if len(b.jobs) == 0 {
		return &workerpb.FetchJobResponse{HasJob: false}, nil
	}
	job := b.jobs[0]
	b.jobs = b.jobs[1:]
	return job, nil
}

func (b *mockGRPCBackend) PublishResult(ctx context.Context, req *workerpb.PublishResultRequest) (*workerpb.PublishResultResponse, error) {
	if err := b.checkAuth(ctx); err != nil {
		return nil, err
	}
	b.mu.Lock()
	if b.publishFailuresLeft > 0 {
		b.publishFailuresLeft--
		b.mu.Unlock()
		return nil, status.Error(codes.Unavailable, "transient publish error")
	}
	b.published = append(b.published, req)
	notify := b.publishedNotify
	b.mu.Unlock()
	if notify != nil {
		notify <- req
	}
	return &workerpb.PublishResultResponse{Accepted: true}, nil
}

func (b *mockGRPCBackend) lastPublished() *workerpb.PublishResultRequest {
	b.mu.Lock()
	defer b.mu.Unlock()
	if len(b.published) == 0 {
		return nil
	}
	return b.published[len(b.published)-1]
}

func newTestHarness(t *testing.T, backend *mockGRPCBackend, proc runner.Processor, httpHandler http.Handler) (*Pipeline, string, string, func()) {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	srv := grpc.NewServer()
	workerpb.RegisterContentWorkerServiceServer(srv, backend)
	go func() {
		_ = srv.Serve(lis)
	}()

	grpcClient, err := client.NewGRPCClient(
		"passthrough:///bufnet",
		backend.token,
		true,
		grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
			return lis.DialContext(ctx)
		}),
	)
	if err != nil {
		srv.Stop()
		t.Fatalf("NewGRPCClient failed: %v", err)
	}

	httpServer := httptest.NewServer(httpHandler)
	tempDir := t.TempDir()

	cfg := config.Config{
		WorkerID:         "test-worker",
		GRPCAddr:         "passthrough:///bufnet",
		GRPCToken:        backend.token,
		GRPCInsecure:     true,
		Concurrency:      1,
		ProcessorBin:     "fake",
		TempDir:          tempDir,
		FetchWaitSeconds: 1,
		JobTimeout:       10 * time.Second,
		HTTPTimeout:      5 * time.Second,
		PublishRetries:   4,
		BackoffInitial:   5 * time.Millisecond,
		BackoffMax:       20 * time.Millisecond,
		MaxFullTextBytes: 65536,
	}

	p := New(grpcClient, client.NewObjectClientWithHTTP(httpServer.Client()), proc, cfg, nil)
	cleanup := func() {
		httpServer.Close()
		_ = grpcClient.Close()
		srv.Stop()
		_ = lis.Close()
	}
	return p, httpServer.URL, tempDir, cleanup
}

func assertDirEmpty(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("ReadDir(%s) failed: %v", dir, err)
	}
	if len(entries) != 0 {
		t.Fatalf("expected temp dir %s to be clean, found %d entries", dir, len(entries))
	}
}

func TestPipelineProcessSnapshotSuccessAndRetry(t *testing.T) {
	backend := &mockGRPCBackend{
		token:               "worker-secret",
		publishFailuresLeft: 2,
	}

	var mu sync.Mutex
	var previewBytes []byte
	var fullTextBytes []byte
	httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/src":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("raw image bytes"))
		case r.Method == http.MethodPut && r.URL.Path == "/preview":
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			previewBytes = b
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodPut && r.URL.Path == "/fulltext":
			b, _ := io.ReadAll(r.Body)
			mu.Lock()
			fullTextBytes = b
			mu.Unlock()
			w.WriteHeader(http.StatusOK)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})

	takenAt := "2024-05-10T14:30:00Z"
	camera := "Canon EOS R6"
	lat := 59.93428
	lon := 30.3351

	proc := &fakeProcessor{
		fn: func(ctx context.Context, req runner.Request) (runner.Response, error) {
			if err := os.WriteFile(req.PreviewOutPath, []byte("jpeg-preview-data"), 0o600); err != nil {
				return runner.Response{}, err
			}
			if err := os.WriteFile(req.FullTextOutPath, []byte("Extracted OCR Full Text Серчи"), 0o600); err != nil {
				return runner.Response{}, err
			}
			return runner.Response{
				SHA256:          strings.Repeat("c", 64),
				ActualSize:      15,
				PreviewCreated:  true,
				FullTextCreated: true,
				SnippetText:     "Extracted OCR",
				AutoTags:        []string{"camera", "document"},
				Exif: runner.Exif{
					TakenAt:     &takenAt,
					CameraModel: &camera,
					Latitude:    &lat,
					Longitude:   &lon,
				},
				Warnings: []string{"minor warning"},
			}, nil
		},
	}

	p, baseURL, tempDir, cleanup := newTestHarness(t, backend, proc, httpHandler)
	defer cleanup()

	job := &workerpb.FetchJobResponse{
		HasJob:            true,
		JobId:             101,
		JobType:           workerpb.JobType_JOB_TYPE_PROCESS_SNAPSHOT,
		SnapshotId:        55,
		FileKind:          workerpb.FileKind_FILE_KIND_IMAGE,
		MimeType:          "image/jpeg",
		FileName:          "photo.jpg",
		SourceDownloadUrl: baseURL + "/src",
		PreviewUploadUrl:  baseURL + "/preview",
		FullTextUploadUrl: baseURL + "/fulltext",
		LeaseSeconds:      60,
	}

	if err := p.ProcessJob(context.Background(), job); err != nil {
		t.Fatalf("ProcessJob failed: %v", err)
	}

	pub := backend.lastPublished()
	if pub == nil {
		t.Fatal("expected PublishResult to be called")
	}
	if !pub.GetSuccess() || pub.GetJobId() != 101 {
		t.Fatalf("unexpected PublishResult: %+v", pub)
	}
	if !pub.GetPreviewUploaded() || !pub.GetFullTextUploaded() {
		t.Fatalf("expected preview and full_text uploaded flags true: %+v", pub)
	}
	if pub.GetSha256() != strings.Repeat("c", 64) || pub.GetActualSize() != 15 {
		t.Fatalf("unexpected hash/size: %+v", pub)
	}
	if pub.GetFullText() != "Extracted OCR Full Text Серчи" || pub.GetSnippetText() != "Extracted OCR" {
		t.Fatalf("unexpected text fields: full=%q snippet=%q", pub.GetFullText(), pub.GetSnippetText())
	}
	if pub.GetCameraModel() != camera || pub.GetLatitude() != lat || pub.GetLongitude() != lon || pub.GetTakenAt() == nil {
		t.Fatalf("unexpected EXIF fields: %+v", pub)
	}
	if string(previewBytes) != "jpeg-preview-data" || string(fullTextBytes) != "Extracted OCR Full Text Серчи" {
		t.Fatalf("unexpected uploaded objects: preview=%q full=%q", string(previewBytes), string(fullTextBytes))
	}
	assertDirEmpty(t, tempDir)
}

func TestPipelineDeleteBlobSkipsProcessor(t *testing.T) {
	backend := &mockGRPCBackend{token: "worker-secret"}
	var deleted atomic.Int32
	httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete && r.URL.Path == "/blob/99" {
			deleted.Add(1)
			w.WriteHeader(http.StatusNoContent)
			return
		}
		w.WriteHeader(http.StatusMethodNotAllowed)
	})

	proc := &fakeProcessor{
		fn: func(ctx context.Context, req runner.Request) (runner.Response, error) {
			t.Fatal("C++ processor must not be invoked for DELETE_BLOB")
			return runner.Response{}, nil
		},
	}

	p, baseURL, _, cleanup := newTestHarness(t, backend, proc, httpHandler)
	defer cleanup()

	job := &workerpb.FetchJobResponse{
		HasJob:    true,
		JobId:     202,
		JobType:   workerpb.JobType_JOB_TYPE_DELETE_BLOB,
		DeleteUrl: baseURL + "/blob/99",
	}

	if err := p.ProcessJob(context.Background(), job); err != nil {
		t.Fatalf("ProcessJob(DELETE_BLOB) failed: %v", err)
	}
	if deleted.Load() != 1 {
		t.Fatal("expected HTTP DELETE to be issued once")
	}
	if proc.CallCount() != 0 {
		t.Fatal("expected 0 processor calls")
	}
	pub := backend.lastPublished()
	if pub == nil || !pub.GetSuccess() || pub.GetJobId() != 202 {
		t.Fatalf("unexpected PublishResult: %+v", pub)
	}
}

func TestPipelineDownloadAndUploadFailures(t *testing.T) {
	cases := []struct {
		name           string
		srcStatus      int
		previewStatus  int
		fullTextStatus int
		procErr        error
		wantErrSubstr  string
	}{
		{
			name:          "download failure",
			srcStatus:     http.StatusInternalServerError,
			previewStatus: http.StatusOK,
			fullTextStatus: http.StatusOK,
			wantErrSubstr: "download source failed",
		},
		{
			name:           "preview upload failure",
			srcStatus:      http.StatusOK,
			previewStatus:  http.StatusServiceUnavailable,
			fullTextStatus: http.StatusOK,
			wantErrSubstr:  "upload preview failed",
		},
		{
			name:           "full text upload failure",
			srcStatus:      http.StatusOK,
			previewStatus:  http.StatusOK,
			fullTextStatus: http.StatusBadGateway,
			wantErrSubstr:  "upload full_text failed",
		},
		{
			name:           "processor crash",
			srcStatus:      http.StatusOK,
			previewStatus:  http.StatusOK,
			fullTextStatus: http.StatusOK,
			procErr:        runner.ErrProcessCrashed,
			wantErrSubstr:  "processor failed",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			backend := &mockGRPCBackend{token: "worker-secret"}
			httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/src":
					w.WriteHeader(tc.srcStatus)
					if tc.srcStatus == http.StatusOK {
						_, _ = w.Write([]byte("payload"))
					}
				case "/preview":
					_, _ = io.Copy(io.Discard, r.Body)
					w.WriteHeader(tc.previewStatus)
				case "/fulltext":
					_, _ = io.Copy(io.Discard, r.Body)
					w.WriteHeader(tc.fullTextStatus)
				}
			})

			proc := &fakeProcessor{
				fn: func(ctx context.Context, req runner.Request) (runner.Response, error) {
					if tc.procErr != nil {
						return runner.Response{}, tc.procErr
					}
					_ = os.WriteFile(req.PreviewOutPath, []byte("jpg"), 0o600)
					_ = os.WriteFile(req.FullTextOutPath, []byte("txt"), 0o600)
					return runner.Response{
						SHA256:          strings.Repeat("d", 64),
						ActualSize:      7,
						PreviewCreated:  true,
						FullTextCreated: true,
						SnippetText:     "txt",
					}, nil
				},
			}

			p, baseURL, tempDir, cleanup := newTestHarness(t, backend, proc, httpHandler)
			defer cleanup()

			job := &workerpb.FetchJobResponse{
				HasJob:            true,
				JobId:             303,
				JobType:           workerpb.JobType_JOB_TYPE_PROCESS_SNAPSHOT,
				FileKind:          workerpb.FileKind_FILE_KIND_DOCUMENT,
				MimeType:          "application/pdf",
				SourceDownloadUrl: baseURL + "/src",
				PreviewUploadUrl:  baseURL + "/preview",
				FullTextUploadUrl: baseURL + "/fulltext",
			}

			if err := p.ProcessJob(context.Background(), job); err != nil {
				t.Fatalf("ProcessJob failed to publish failure result: %v", err)
			}
			pub := backend.lastPublished()
			if pub == nil || pub.GetSuccess() {
				t.Fatalf("expected Success=false result, got %+v", pub)
			}
			if !strings.Contains(pub.GetErrorMessage(), tc.wantErrSubstr) {
				t.Fatalf("expected error containing %q, got %q", tc.wantErrSubstr, pub.GetErrorMessage())
			}
			assertDirEmpty(t, tempDir)
		})
	}
}

func TestPipelineRunReconnectsWithBackoff(t *testing.T) {
	notify := make(chan *workerpb.PublishResultRequest, 1)
	backend := &mockGRPCBackend{
		token:             "worker-secret",
		fetchFailuresLeft: 2,
		publishedNotify:   notify,
	}

	httpHandler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})
	proc := &fakeProcessor{
		fn: func(ctx context.Context, req runner.Request) (runner.Response, error) {
			return runner.Response{}, nil
		},
	}

	p, baseURL, _, cleanup := newTestHarness(t, backend, proc, httpHandler)
	defer cleanup()

	backend.mu.Lock()
	backend.jobs = []*workerpb.FetchJobResponse{
		{
			HasJob:    true,
			JobId:     404,
			JobType:   workerpb.JobType_JOB_TYPE_DELETE_BLOB,
			DeleteUrl: baseURL + "/blob/404",
		},
	}
	backend.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- p.Run(ctx)
	}()

	select {
	case pub := <-notify:
		if !pub.GetSuccess() || pub.GetJobId() != 404 {
			t.Fatalf("unexpected published job: %+v", pub)
		}
		cancel()
	case <-time.After(3 * time.Second):
		cancel()
		t.Fatal("timed out waiting for worker loop to reconnect and process job")
	}

	<-done
}
