package objectstore

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultRegion     = "us-east-1"
	defaultPresignTTL = 15 * time.Minute
	maxPresignTTL     = 7 * 24 * time.Hour
)

type Config struct {
	Endpoint  string
	PublicURL string
	AccessKey string
	SecretKey string
	Bucket    string
	Region    string
	UseSSL    bool
	Transport http.RoundTripper
}

type MinIOSigner struct {
	client           *minio.Client
	presignClient    *minio.Client
	bucket           string
	publicPathPrefix string
	now              func() time.Time
}

var (
	_ application.ObjectSigner = (*MinIOSigner)(nil)
	_ application.ObjectCopier = (*MinIOSigner)(nil)
)

func NewMinIOSigner(cfg Config) (*MinIOSigner, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return nil, &shared.ValidationError{Field: "endpoint", Message: "object store endpoint is required"}
	}
	bucket := strings.TrimSpace(cfg.Bucket)
	if bucket == "" {
		return nil, &shared.ValidationError{Field: "bucket", Message: "object store bucket is required"}
	}

	region := strings.TrimSpace(cfg.Region)
	if region == "" {
		region = defaultRegion
	}

	creds := credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, "")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:        creds,
		Secure:       cfg.UseSSL,
		Region:       region,
		BucketLookup: minio.BucketLookupPath,
		Transport:    cfg.Transport,
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %v", shared.ErrStorageUnavailable, err)
	}

	presignClient := client
	var publicPathPrefix string

	if rawPublic := strings.TrimSpace(cfg.PublicURL); rawPublic != "" {
		parsed, parseErr := url.Parse(rawPublic)
		if parseErr != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return nil, &shared.ValidationError{Field: "public_url", Message: "must be a valid http or https URL"}
		}
		publicPathPrefix = strings.TrimRight(parsed.Path, "/")

		presignClient, err = minio.New(parsed.Host, &minio.Options{
			Creds:        creds,
			Secure:       parsed.Scheme == "https",
			Region:       region,
			BucketLookup: minio.BucketLookupPath,
			Transport:    cfg.Transport,
		})
		if err != nil {
			return nil, fmt.Errorf("%w: %v", shared.ErrStorageUnavailable, err)
		}
	}

	return &MinIOSigner{
		client:           client,
		presignClient:    presignClient,
		bucket:           bucket,
		publicPathPrefix: publicPathPrefix,
		now:              time.Now,
	}, nil
}

func (s *MinIOSigner) PresignUpload(ctx context.Context, objectKey string, contentLength int64, ttl time.Duration) (application.PresignedURL, error) {
	if strings.TrimSpace(objectKey) == "" {
		return application.PresignedURL{}, &shared.ValidationError{Field: "object_key", Message: "must not be empty"}
	}
	if contentLength < 0 {
		return application.PresignedURL{}, &shared.ValidationError{Field: "content_length", Message: "must be non-negative"}
	}
	ttl, err := normalizeTTL(ttl)
	if err != nil {
		return application.PresignedURL{}, err
	}

	var extraHeaders http.Header
	if contentLength > 0 {
		extraHeaders = http.Header{
			"Content-Length": []string{strconv.FormatInt(contentLength, 10)},
		}
	}

	u, err := s.presignClient.PresignHeader(ctx, http.MethodPut, s.bucket, objectKey, ttl, nil, extraHeaders)
	if err != nil {
		return application.PresignedURL{}, mapObjectStoreError(err)
	}
	return s.buildPresignedURL(u, ttl), nil
}

func (s *MinIOSigner) PresignDownload(ctx context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	if strings.TrimSpace(objectKey) == "" {
		return application.PresignedURL{}, &shared.ValidationError{Field: "object_key", Message: "must not be empty"}
	}
	ttl, err := normalizeTTL(ttl)
	if err != nil {
		return application.PresignedURL{}, err
	}

	u, err := s.presignClient.Presign(ctx, http.MethodGet, s.bucket, objectKey, ttl, nil)
	if err != nil {
		return application.PresignedURL{}, mapObjectStoreError(err)
	}
	return s.buildPresignedURL(u, ttl), nil
}

func (s *MinIOSigner) PresignDelete(ctx context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	if strings.TrimSpace(objectKey) == "" {
		return application.PresignedURL{}, &shared.ValidationError{Field: "object_key", Message: "must not be empty"}
	}
	ttl, err := normalizeTTL(ttl)
	if err != nil {
		return application.PresignedURL{}, err
	}

	u, err := s.presignClient.Presign(ctx, http.MethodDelete, s.bucket, objectKey, ttl, nil)
	if err != nil {
		return application.PresignedURL{}, mapObjectStoreError(err)
	}
	return s.buildPresignedURL(u, ttl), nil
}

func (s *MinIOSigner) CopyObject(ctx context.Context, srcKey, dstKey string) error {
	if strings.TrimSpace(srcKey) == "" {
		return &shared.ValidationError{Field: "src_key", Message: "must not be empty"}
	}
	if strings.TrimSpace(dstKey) == "" {
		return &shared.ValidationError{Field: "dst_key", Message: "must not be empty"}
	}

	src := minio.CopySrcOptions{
		Bucket: s.bucket,
		Object: srcKey,
	}
	dst := minio.CopyDestOptions{
		Bucket: s.bucket,
		Object: dstKey,
	}

	if _, err := s.client.CopyObject(ctx, dst, src); err != nil {
		return mapObjectStoreError(err)
	}
	return nil
}

func (s *MinIOSigner) PurgeBucket(ctx context.Context) (int, error) {
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return 0, mapObjectStoreError(err)
	}
	if !exists {
		return 0, nil
	}

	deleted := 0
	for obj := range s.client.ListObjects(ctx, s.bucket, minio.ListObjectsOptions{Recursive: true}) {
		if obj.Err != nil {
			return deleted, mapObjectStoreError(obj.Err)
		}
		if obj.Key == "" {
			continue
		}
		if err := s.client.RemoveObject(ctx, s.bucket, obj.Key, minio.RemoveObjectOptions{}); err != nil {
			return deleted, mapObjectStoreError(err)
		}
		deleted++
	}
	return deleted, nil
}

func (s *MinIOSigner) buildPresignedURL(u *url.URL, ttl time.Duration) application.PresignedURL {
	if s.publicPathPrefix != "" {
		u.Path = s.publicPathPrefix + u.Path
	}
	return application.PresignedURL{
		URL:       u.String(),
		ExpiresAt: s.now().UTC().Add(ttl),
	}
}

func normalizeTTL(ttl time.Duration) (time.Duration, error) {
	if ttl == 0 {
		return defaultPresignTTL, nil
	}
	if ttl < time.Second || ttl > maxPresignTTL {
		return 0, &shared.ValidationError{Field: "ttl", Message: "must be between 1 second and 7 days"}
	}
	return ttl, nil
}

func mapObjectStoreError(err error) error {
	if err == nil {
		return nil
	}
	var minioErr minio.ErrorResponse
	if errors.As(err, &minioErr) {
		if minioErr.Code == "NoSuchKey" {
			return fmt.Errorf("%w: %s", shared.ErrNotFound, minioErr.Message)
		}
	}
	return fmt.Errorf("%w: %v", shared.ErrStorageUnavailable, err)
}
