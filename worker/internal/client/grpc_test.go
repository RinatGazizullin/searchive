package client

import (
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	workerpb "github.com/RinatGazizullin/searchive/gen/go/worker/v1"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
)

type mockWorkerServer struct {
	workerpb.UnimplementedContentWorkerServiceServer
	expectedAuth      string
	failPublishCount  atomic.Int32
	publishAttempts   atomic.Int32
	unauthOnPublish   bool
}

func (s *mockWorkerServer) checkAuth(ctx context.Context) error {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return status.Error(codes.Unauthenticated, "missing metadata")
	}
	vals := md.Get("authorization")
	if len(vals) == 0 || vals[0] != s.expectedAuth {
		return status.Error(codes.Unauthenticated, "invalid token")
	}
	return nil
}

func (s *mockWorkerServer) FetchJob(ctx context.Context, req *workerpb.FetchJobRequest) (*workerpb.FetchJobResponse, error) {
	if err := s.checkAuth(ctx); err != nil {
		return nil, err
	}
	return &workerpb.FetchJobResponse{
		HasJob:  true,
		JobId:   77,
		JobType: workerpb.JobType_JOB_TYPE_DELETE_BLOB,
	}, nil
}

func (s *mockWorkerServer) PublishResult(ctx context.Context, req *workerpb.PublishResultRequest) (*workerpb.PublishResultResponse, error) {
	if err := s.checkAuth(ctx); err != nil {
		return nil, err
	}
	attempt := s.publishAttempts.Add(1)
	if s.unauthOnPublish {
		return nil, status.Error(codes.InvalidArgument, "bad request")
	}
	if attempt <= s.failPublishCount.Load() {
		return nil, status.Error(codes.Unavailable, "temporary server failure")
	}
	return &workerpb.PublishResultResponse{Accepted: true}, nil
}

func startMockGRPCServer(t *testing.T, srv *mockWorkerServer) (*GRPCClient, func()) {
	t.Helper()
	lis := bufconn.Listen(1024 * 1024)
	grpcServer := grpc.NewServer()
	workerpb.RegisterContentWorkerServiceServer(grpcServer, srv)
	go func() {
		_ = grpcServer.Serve(lis)
	}()

	dialer := grpc.WithContextDialer(func(ctx context.Context, _ string) (net.Conn, error) {
		return lis.DialContext(ctx)
	})

	c, err := NewGRPCClient("passthrough:///bufnet", "test-secret", true, dialer)
	if err != nil {
		grpcServer.Stop()
		t.Fatalf("NewGRPCClient failed: %v", err)
	}

	cleanup := func() {
		_ = c.Close()
		grpcServer.Stop()
		_ = lis.Close()
	}
	return c, cleanup
}

func TestGRPCClientBearerAuthAndRetry(t *testing.T) {
	srv := &mockWorkerServer{expectedAuth: "Bearer test-secret"}
	srv.failPublishCount.Store(2)

	c, cleanup := startMockGRPCServer(t, srv)
	defer cleanup()

	job, err := c.FetchJob(context.Background(), "w-1", 10)
	if err != nil {
		t.Fatalf("FetchJob failed: %v", err)
	}
	if !job.GetHasJob() || job.GetJobId() != 77 {
		t.Fatalf("unexpected job response: %+v", job)
	}

	resp, err := c.PublishResultWithRetry(
		context.Background(),
		&workerpb.PublishResultRequest{JobId: 77, Success: true},
		4,
		5*time.Millisecond,
		20*time.Millisecond,
	)
	if err != nil {
		t.Fatalf("PublishResultWithRetry failed: %v", err)
	}
	if !resp.GetAccepted() {
		t.Fatal("expected Accepted=true")
	}
	if srv.publishAttempts.Load() != 3 {
		t.Fatalf("expected 3 attempts, got %d", srv.publishAttempts.Load())
	}
}

func TestGRPCClientRejectsBadAuthWithoutRetry(t *testing.T) {
	srv := &mockWorkerServer{expectedAuth: "Bearer different-secret"}
	c, cleanup := startMockGRPCServer(t, srv)
	defer cleanup()

	_, err := c.FetchJob(context.Background(), "w-1", 5)
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %v", err)
	}

	_, err = c.PublishResultWithRetry(
		context.Background(),
		&workerpb.PublishResultRequest{JobId: 1, Success: true},
		5,
		5*time.Millisecond,
		10*time.Millisecond,
	)
	if status.Code(err) != codes.Unauthenticated {
		t.Fatalf("expected Unauthenticated, got %v", err)
	}
	if srv.publishAttempts.Load() != 0 {
		t.Fatalf("expected 0 accepted attempts before auth check, got %d", srv.publishAttempts.Load())
	}
}

func TestObjectClientTransfer(t *testing.T) {
	var uploadedBody []byte
	var uploadedCT string
	var deleted atomic.Int32

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/source":
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello object payload"))
		case "/upload":
			uploadedCT = r.Header.Get("Content-Type")
			b, _ := io.ReadAll(r.Body)
			uploadedBody = b
			w.WriteHeader(http.StatusOK)
		case "/delete":
			deleted.Add(1)
			w.WriteHeader(http.StatusNoContent)
		case "/delete-missing":
			w.WriteHeader(http.StatusNotFound)
		case "/fail":
			w.WriteHeader(http.StatusInternalServerError)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ts.Close()

	oc := NewObjectClientWithHTTP(ts.Client())
	tmpDir := t.TempDir()
	dst := filepath.Join(tmpDir, "source.bin")

	n, err := oc.DownloadToFile(context.Background(), ts.URL+"/source", dst)
	if err != nil {
		t.Fatalf("DownloadToFile failed: %v", err)
	}
	if n != int64(len("hello object payload")) {
		t.Fatalf("unexpected byte count: %d", n)
	}

	if err := oc.UploadFile(context.Background(), ts.URL+"/upload", dst, "text/plain"); err != nil {
		t.Fatalf("UploadFile failed: %v", err)
	}
	if string(uploadedBody) != "hello object payload" || uploadedCT != "text/plain" {
		t.Fatalf("unexpected upload payload=%q ct=%q", string(uploadedBody), uploadedCT)
	}

	if err := oc.DeleteObject(context.Background(), ts.URL+"/delete"); err != nil {
		t.Fatalf("DeleteObject failed: %v", err)
	}
	if deleted.Load() != 1 {
		t.Fatal("expected delete endpoint to be called once")
	}
	if err := oc.DeleteObject(context.Background(), ts.URL+"/delete-missing"); err != nil {
		t.Fatalf("DeleteObject 404 should succeed idempotently: %v", err)
	}
	if _, err := oc.DownloadToFile(context.Background(), ts.URL+"/fail", filepath.Join(tmpDir, "fail.bin")); err == nil {
		t.Fatal("expected error on HTTP 500 download")
	}
	if _, err := os.Stat(filepath.Join(tmpDir, "fail.bin")); !os.IsNotExist(err) {
		t.Fatal("failed download should not leave partial file")
	}
}
