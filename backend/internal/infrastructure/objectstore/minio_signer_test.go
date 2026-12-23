package objectstore

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type countingFailTransport struct {
	calls atomic.Int32
	err   error
}

func (c *countingFailTransport) RoundTrip(*http.Request) (*http.Response, error) {
	c.calls.Add(1)
	if c.err != nil {
		return nil, c.err
	}
	return nil, errors.New("network access forbidden in offline presign test")
}

func TestMinIOSignerPresignOffline(t *testing.T) {
	transport := &countingFailTransport{}
	fixedNow := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)

	signer, err := NewMinIOSigner(Config{
		Endpoint:  "minio.internal:9000",
		AccessKey: "test-access-key",
		SecretKey: "test-secret-key",
		Bucket:    "searchive",
		Region:    "eu-central-1",
		UseSSL:    false,
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("NewMinIOSigner failed: %v", err)
	}
	signer.now = func() time.Time { return fixedNow }

	ctx := context.Background()

	uploadRes, err := signer.PresignUpload(ctx, "blobs/42/abcdef", 4096, 10*time.Minute)
	if err != nil {
		t.Fatalf("PresignUpload failed: %v", err)
	}
	if transport.calls.Load() != 0 {
		t.Fatalf("expected 0 network calls during PresignUpload, got %d", transport.calls.Load())
	}

	parsed, err := url.Parse(uploadRes.URL)
	if err != nil {
		t.Fatalf("parse upload URL: %v", err)
	}
	if parsed.Scheme != "http" || parsed.Host != "minio.internal:9000" {
		t.Fatalf("unexpected upload URL host/scheme: %s", uploadRes.URL)
	}
	if parsed.Path != "/searchive/blobs/42/abcdef" {
		t.Fatalf("unexpected upload URL path: %s", parsed.Path)
	}
	q := parsed.Query()
	if q.Get("X-Amz-Algorithm") != "AWS4-HMAC-SHA256" {
		t.Fatalf("missing SigV4 algorithm: %s", uploadRes.URL)
	}
	if !strings.Contains(q.Get("X-Amz-Credential"), "/eu-central-1/s3/aws4_request") {
		t.Fatalf("expected region eu-central-1 in credential, got %s", q.Get("X-Amz-Credential"))
	}
	if q.Get("X-Amz-Expires") != "600" {
		t.Fatalf("expected X-Amz-Expires=600, got %s", q.Get("X-Amz-Expires"))
	}
	if !strings.Contains(q.Get("X-Amz-SignedHeaders"), "content-length") {
		t.Fatalf("expected content-length in X-Amz-SignedHeaders, got %s", q.Get("X-Amz-SignedHeaders"))
	}
	if !uploadRes.ExpiresAt.Equal(fixedNow.Add(10 * time.Minute)) {
		t.Fatalf("unexpected ExpiresAt: got %v, want %v", uploadRes.ExpiresAt, fixedNow.Add(10*time.Minute))
	}

	downloadRes, err := signer.PresignDownload(ctx, "blobs/42/abcdef", 5*time.Minute)
	if err != nil {
		t.Fatalf("PresignDownload failed: %v", err)
	}
	if !strings.Contains(downloadRes.URL, "X-Amz-Signature=") {
		t.Fatalf("expected signature in download URL: %s", downloadRes.URL)
	}

	deleteRes, err := signer.PresignDelete(ctx, "blobs/42/abcdef", 5*time.Minute)
	if err != nil {
		t.Fatalf("PresignDelete failed: %v", err)
	}
	if !strings.Contains(deleteRes.URL, "X-Amz-Signature=") {
		t.Fatalf("expected signature in delete URL: %s", deleteRes.URL)
	}

	if transport.calls.Load() != 0 {
		t.Fatalf("expected 0 total network calls across all presign operations, got %d", transport.calls.Load())
	}
}

func TestMinIOSignerPublicURLRewriteOffline(t *testing.T) {
	transport := &countingFailTransport{}

	signer, err := NewMinIOSigner(Config{
		Endpoint:  "127.0.0.1:9000",
		PublicURL: "https://files.searchive.example/storage",
		AccessKey: "key",
		SecretKey: "secret",
		Bucket:    "searchive",
		Region:    "us-east-1",
		UseSSL:    false,
		Transport: transport,
	})
	if err != nil {
		t.Fatalf("NewMinIOSigner failed: %v", err)
	}

	res, err := signer.PresignDownload(context.Background(), "blobs/1/item", 0)
	if err != nil {
		t.Fatalf("PresignDownload failed: %v", err)
	}
	if transport.calls.Load() != 0 {
		t.Fatalf("expected 0 network calls, got %d", transport.calls.Load())
	}

	parsed, err := url.Parse(res.URL)
	if err != nil {
		t.Fatalf("parse URL: %v", err)
	}
	if parsed.Scheme != "https" {
		t.Fatalf("expected https scheme, got %s", parsed.Scheme)
	}
	if parsed.Host != "files.searchive.example" {
		t.Fatalf("expected public host, got %s", parsed.Host)
	}
	if parsed.Path != "/storage/searchive/blobs/1/item" {
		t.Fatalf("unexpected rewritten path: %s", parsed.Path)
	}
	if parsed.Query().Get("X-Amz-Expires") != "900" {
		t.Fatalf("expected default 15m (900s) TTL, got %s", parsed.Query().Get("X-Amz-Expires"))
	}
}

func TestMinIOSignerValidationErrors(t *testing.T) {
	if _, err := NewMinIOSigner(Config{Bucket: "b"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty endpoint, got %v", err)
	}
	if _, err := NewMinIOSigner(Config{Endpoint: "localhost:9000"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty bucket, got %v", err)
	}
	if _, err := NewMinIOSigner(Config{Endpoint: "localhost:9000", Bucket: "b", PublicURL: "ftp://bad"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for bad public URL, got %v", err)
	}

	signer, err := NewMinIOSigner(Config{
		Endpoint:  "localhost:9000",
		AccessKey: "k",
		SecretKey: "s",
		Bucket:    "b",
		Region:    "us-east-1",
		Transport: &countingFailTransport{},
	})
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	ctx := context.Background()
	if _, err := signer.PresignUpload(ctx, "", 10, time.Minute); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty key, got %v", err)
	}
	if _, err := signer.PresignUpload(ctx, "k", -1, time.Minute); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for negative size, got %v", err)
	}
	if _, err := signer.PresignUpload(ctx, "k", 10, 8*24*time.Hour); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for excessive ttl, got %v", err)
	}
	if _, err := signer.PresignDownload(ctx, "", time.Minute); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty key, got %v", err)
	}
	if _, err := signer.PresignDelete(ctx, "", time.Minute); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty key, got %v", err)
	}
	if err := signer.CopyObject(ctx, "", "dst"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty srcKey, got %v", err)
	}
	if err := signer.CopyObject(ctx, "src", ""); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for empty dstKey, got %v", err)
	}
}

func TestMinIOSignerCopyObjectSuccessAndErrors(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		var gotCopySource string
		var gotPath string

		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodHead {
				w.Header().Set("Content-Length", "128")
				w.Header().Set("ETag", `"abc123"`)
				w.WriteHeader(http.StatusOK)
				return
			}
			gotCopySource = r.Header.Get("X-Amz-Copy-Source")
			gotPath = r.URL.Path
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><CopyObjectResult><ETag>"abc123"</ETag><LastModified>2026-12-21T12:00:00.000Z</LastModified></CopyObjectResult>`))
		}))
		defer srv.Close()

		parsed, _ := url.Parse(srv.URL)
		signer, err := NewMinIOSigner(Config{
			Endpoint:  parsed.Host,
			AccessKey: "key",
			SecretKey: "secret",
			Bucket:    "searchive",
			Region:    "us-east-1",
		})
		if err != nil {
			t.Fatalf("NewMinIOSigner failed: %v", err)
		}

		if err := signer.CopyObject(context.Background(), "blobs/1/src", "blobs/2/dst"); err != nil {
			t.Fatalf("CopyObject failed: %v", err)
		}
		if gotPath != "/searchive/blobs/2/dst" {
			t.Fatalf("unexpected destination path: %s", gotPath)
		}
		if gotCopySource != "/searchive/blobs/1/src" && gotCopySource != "searchive/blobs/1/src" {
			t.Fatalf("unexpected copy source header: %s", gotCopySource)
		}
	})

	t.Run("not found mapped", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusNotFound)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?><Error><Code>NoSuchKey</Code><Message>The specified key does not exist.</Message></Error>`))
		}))
		defer srv.Close()

		parsed, _ := url.Parse(srv.URL)
		signer, err := NewMinIOSigner(Config{
			Endpoint:  parsed.Host,
			AccessKey: "key",
			SecretKey: "secret",
			Bucket:    "searchive",
			Region:    "us-east-1",
		})
		if err != nil {
			t.Fatalf("NewMinIOSigner failed: %v", err)
		}

		err = signer.CopyObject(context.Background(), "blobs/1/missing", "blobs/2/dst")
		if !errors.Is(err, shared.ErrNotFound) {
			t.Fatalf("expected ErrNotFound, got %v", err)
		}
	})

	t.Run("network error mapped to ErrStorageUnavailable", func(t *testing.T) {
		signer, err := NewMinIOSigner(Config{
			Endpoint:  "127.0.0.1:1",
			AccessKey: "key",
			SecretKey: "secret",
			Bucket:    "searchive",
			Region:    "us-east-1",
			Transport: &countingFailTransport{err: errors.New("connection refused")},
		})
		if err != nil {
			t.Fatalf("NewMinIOSigner failed: %v", err)
		}

		err = signer.CopyObject(context.Background(), "blobs/1/src", "blobs/2/dst")
		if !errors.Is(err, shared.ErrStorageUnavailable) {
			t.Fatalf("expected ErrStorageUnavailable, got %v", err)
		}
	})
}

func TestMinIOSignerPurgeBucket(t *testing.T) {
	var deleted []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.Method == http.MethodHead && r.URL.Path == "/searchive/":
			w.WriteHeader(http.StatusOK)
		case r.Method == http.MethodGet && r.URL.Path == "/searchive/":
			w.Header().Set("Content-Type", "application/xml")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte(`<?xml version="1.0" encoding="UTF-8"?>
<ListBucketResult xmlns="http://s3.amazonaws.com/doc/2006-03-01/">
  <Name>searchive</Name>
  <IsTruncated>false</IsTruncated>
  <Contents><Key>blobs/1/a.bin</Key><Size>12</Size></Contents>
  <Contents><Key>previews/1/a.jpg</Key><Size>34</Size></Contents>
</ListBucketResult>`))
		case r.Method == http.MethodDelete:
			deleted = append(deleted, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	parsed, _ := url.Parse(srv.URL)
	signer, err := NewMinIOSigner(Config{
		Endpoint:  parsed.Host,
		AccessKey: "key",
		SecretKey: "secret",
		Bucket:    "searchive",
		Region:    "us-east-1",
	})
	if err != nil {
		t.Fatalf("NewMinIOSigner failed: %v", err)
	}

	n, err := signer.PurgeBucket(context.Background())
	if err != nil {
		t.Fatalf("PurgeBucket failed: %v", err)
	}
	if n != 2 || len(deleted) != 2 {
		t.Fatalf("expected 2 deleted objects, got n=%d deleted=%v", n, deleted)
	}
}
