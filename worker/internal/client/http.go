package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

type ObjectClient struct {
	httpClient *http.Client
}

func NewObjectClient(timeout time.Duration) *ObjectClient {
	if timeout <= 0 {
		timeout = 2 * time.Minute
	}
	return &ObjectClient{
		httpClient: &http.Client{Timeout: timeout},
	}
}

func NewObjectClientWithHTTP(hc *http.Client) *ObjectClient {
	if hc == nil {
		return NewObjectClient(2 * time.Minute)
	}
	return &ObjectClient{httpClient: hc}
}

func (c *ObjectClient) DownloadToFile(ctx context.Context, rawURL, destPath string) (int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, fmt.Errorf("build download request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("download source: %w", err)
	}
	defer func() {
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return 0, fmt.Errorf("download source unexpected status: %d", resp.StatusCode)
	}

	file, err := os.Create(destPath)
	if err != nil {
		return 0, fmt.Errorf("create temp download file: %w", err)
	}

	buf := make([]byte, 64*1024)
	written, copyErr := io.CopyBuffer(file, resp.Body, buf)
	closeErr := file.Close()
	if copyErr != nil {
		_ = os.Remove(destPath)
		return 0, fmt.Errorf("stream download to file: %w", copyErr)
	}
	if closeErr != nil {
		_ = os.Remove(destPath)
		return 0, fmt.Errorf("close downloaded file: %w", closeErr)
	}

	return written, nil
}

func (c *ObjectClient) UploadFile(ctx context.Context, rawURL, srcPath, contentType string) error {
	file, err := os.Open(srcPath)
	if err != nil {
		return fmt.Errorf("open upload source: %w", err)
	}
	defer func() {
		_ = file.Close()
	}()

	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("stat upload source: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, rawURL, file)
	if err != nil {
		return fmt.Errorf("build upload request: %w", err)
	}
	req.ContentLength = info.Size()
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("upload artifact: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("upload artifact unexpected status: %d", resp.StatusCode)
	}
	return nil
}

func (c *ObjectClient) DeleteObject(ctx context.Context, rawURL string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, rawURL, nil)
	if err != nil {
		return fmt.Errorf("build delete request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("delete object: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, resp.Body)
		_ = resp.Body.Close()
	}()

	if resp.StatusCode == http.StatusNotFound {
		return nil
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("delete object unexpected status: %d", resp.StatusCode)
	}
	return nil
}
