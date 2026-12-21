package runner

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestHelperProcessorProcess(t *testing.T) {
	if os.Getenv("GO_WANT_HELPER_PROCESS") != "1" {
		return
	}
	scanner := bufio.NewScanner(os.Stdin)
	scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	pid := os.Getpid()
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req Request
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			os.Exit(2)
		}
		switch req.InputPath {
		case "CRASH":
			_, _ = fmt.Fprintln(os.Stderr, "simulated fatal crash")
			os.Exit(137)
		case "SLEEP":
			time.Sleep(5 * time.Second)
		case "BAD_JSON":
			_, _ = fmt.Fprintln(os.Stdout, "{not-valid-json")
			continue
		case "APP_ERROR":
			resp := Response{
				SHA256:     strings.Repeat("a", 64),
				ActualSize: 42,
				Error:      "corrupt input",
			}
			b, _ := json.Marshal(resp)
			_, _ = fmt.Fprintln(os.Stdout, string(b))
			continue
		}

		resp := Response{
			SHA256:      strings.Repeat("b", 64),
			ActualSize:  128,
			SnippetText: fmt.Sprintf("pid=%d path=%s", pid, req.InputPath),
		}
		b, _ := json.Marshal(resp)
		_, _ = fmt.Fprintln(os.Stdout, string(b))
	}
	os.Exit(0)
}

func newHelperPool(t *testing.T, workers int, timeout time.Duration) *Pool {
	t.Helper()
	pool, err := NewPool(PoolConfig{
		BinaryPath:     os.Args[0],
		Args:           []string{"-test.run=TestHelperProcessorProcess"},
		Env:            []string{"GO_WANT_HELPER_PROCESS=1"},
		Workers:        workers,
		DefaultTimeout: timeout,
	})
	if err != nil {
		t.Fatalf("NewPool failed: %v", err)
	}
	t.Cleanup(func() {
		_ = pool.Close()
	})
	return pool
}

func TestPoolPersistentNormalProcessing(t *testing.T) {
	pool := newHelperPool(t, 1, 5*time.Second)

	resp1, err := pool.Process(context.Background(), Request{InputPath: "doc1.txt", FileKind: "document"})
	if err != nil {
		t.Fatalf("first Process failed: %v", err)
	}
	resp2, err := pool.Process(context.Background(), Request{InputPath: "doc2.txt", FileKind: "document"})
	if err != nil {
		t.Fatalf("second Process failed: %v", err)
	}

	pid1 := strings.Fields(resp1.SnippetText)[0]
	pid2 := strings.Fields(resp2.SnippetText)[0]
	if pid1 != pid2 {
		t.Fatalf("expected persistent worker PID to stay identical, got %s vs %s", pid1, pid2)
	}
	if pool.RespawnCount() != 0 {
		t.Fatalf("expected 0 respawns, got %d", pool.RespawnCount())
	}
}

func TestPoolAppErrorKeepsWorkerAlive(t *testing.T) {
	pool := newHelperPool(t, 1, 5*time.Second)

	okResp, err := pool.Process(context.Background(), Request{InputPath: "ok.txt"})
	if err != nil {
		t.Fatalf("initial Process failed: %v", err)
	}
	errResp, err := pool.Process(context.Background(), Request{InputPath: "APP_ERROR"})
	if err != nil {
		t.Fatalf("app error should not return transport error: %v", err)
	}
	if errResp.Error != "corrupt input" {
		t.Fatalf("unexpected error field: %q", errResp.Error)
	}
	afterResp, err := pool.Process(context.Background(), Request{InputPath: "after.txt"})
	if err != nil {
		t.Fatalf("subsequent Process failed: %v", err)
	}

	if strings.Fields(okResp.SnippetText)[0] != strings.Fields(afterResp.SnippetText)[0] {
		t.Fatal("worker should not have respawned after clean application error")
	}
	if pool.RespawnCount() != 0 {
		t.Fatalf("expected 0 respawns, got %d", pool.RespawnCount())
	}
}

func TestPoolCrashRecoveryAndRespawn(t *testing.T) {
	pool := newHelperPool(t, 1, 5*time.Second)

	before, err := pool.Process(context.Background(), Request{InputPath: "before.txt"})
	if err != nil {
		t.Fatalf("before crash Process failed: %v", err)
	}

	_, err = pool.Process(context.Background(), Request{InputPath: "CRASH"})
	if !errors.Is(err, ErrProcessCrashed) {
		t.Fatalf("expected ErrProcessCrashed, got %v", err)
	}

	if pool.RespawnCount() != 1 {
		t.Fatalf("expected 1 respawn after crash, got %d", pool.RespawnCount())
	}

	after, err := pool.Process(context.Background(), Request{InputPath: "after.txt"})
	if err != nil {
		t.Fatalf("after crash Process failed: %v", err)
	}

	if strings.Fields(before.SnippetText)[0] == strings.Fields(after.SnippetText)[0] {
		t.Fatalf("expected new PID after respawn, got identical %s", after.SnippetText)
	}
}

func TestPoolTimeoutKillsAndRespawns(t *testing.T) {
	pool := newHelperPool(t, 1, 150*time.Millisecond)

	before, err := pool.Process(context.Background(), Request{InputPath: "fast.txt"})
	if err != nil {
		t.Fatalf("initial Process failed: %v", err)
	}

	_, err = pool.Process(context.Background(), Request{InputPath: "SLEEP"})
	if !errors.Is(err, ErrProcessTimeout) {
		t.Fatalf("expected ErrProcessTimeout, got %v", err)
	}

	if pool.RespawnCount() != 1 {
		t.Fatalf("expected 1 respawn after timeout, got %d", pool.RespawnCount())
	}

	after, err := pool.Process(context.Background(), Request{InputPath: "fast2.txt"})
	if err != nil {
		t.Fatalf("recovery Process failed: %v", err)
	}
	if strings.Fields(before.SnippetText)[0] == strings.Fields(after.SnippetText)[0] {
		t.Fatal("expected new worker PID after timeout respawn")
	}
}

func TestPoolInvalidJSONTriggersRespawn(t *testing.T) {
	pool := newHelperPool(t, 1, 5*time.Second)

	_, err := pool.Process(context.Background(), Request{InputPath: "BAD_JSON"})
	if !errors.Is(err, ErrProcessCrashed) {
		t.Fatalf("expected ErrProcessCrashed on invalid JSON, got %v", err)
	}
	if pool.RespawnCount() != 1 {
		t.Fatalf("expected 1 respawn, got %d", pool.RespawnCount())
	}

	resp, err := pool.Process(context.Background(), Request{InputPath: "recovered.txt"})
	if err != nil {
		t.Fatalf("recovered Process failed: %v", err)
	}
	if !strings.Contains(resp.SnippetText, "recovered.txt") {
		t.Fatalf("unexpected snippet: %q", resp.SnippetText)
	}
}

func TestPoolConcurrencyAndClose(t *testing.T) {
	pool := newHelperPool(t, 2, 5*time.Second)

	var wg sync.WaitGroup
	errCh := make(chan error, 8)
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			resp, err := pool.Process(context.Background(), Request{InputPath: fmt.Sprintf("item-%d", idx)})
			if err != nil {
				errCh <- err
				return
			}
			if !strings.Contains(resp.SnippetText, fmt.Sprintf("item-%d", idx)) {
				errCh <- fmt.Errorf("unexpected response: %+v", resp)
			}
		}(i)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("concurrent Process error: %v", err)
	}

	if err := pool.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	_, err := pool.Process(context.Background(), Request{InputPath: "after-close"})
	if !errors.Is(err, ErrPoolClosed) {
		t.Fatalf("expected ErrPoolClosed, got %v", err)
	}
}

func TestPoolWithRealCppBinary(t *testing.T) {
	binPath := os.Getenv("SEARCHIVE_PROCESSOR_BIN")
	if binPath == "" {
		t.Skip("SEARCHIVE_PROCESSOR_BIN not set")
	}

	pool, err := NewPool(PoolConfig{
		BinaryPath:     binPath,
		Workers:        2,
		DefaultTimeout: 30 * time.Second,
	})
	if err != nil {
		t.Fatalf("NewPool(real cpp) failed: %v", err)
	}
	defer func() {
		_ = pool.Close()
	}()

	tmpDir := t.TempDir()
	testdataDir := filepath.Join("..", "..", "testdata")

	resp, err := pool.Process(context.Background(), Request{
		InputPath:       filepath.Join(testdataDir, "sample.jpg"),
		FileKind:        "image",
		MimeType:        "image/jpeg",
		FileName:        "sample.jpg",
		PreviewOutPath:  filepath.Join(tmpDir, "preview.jpg"),
		FullTextOutPath: filepath.Join(tmpDir, "full.txt"),
	})
	if err != nil {
		t.Fatalf("real C++ jpeg Process failed: %v", err)
	}
	if resp.Error != "" {
		t.Fatalf("unexpected processor error: %s", resp.Error)
	}
	if len(resp.SHA256) != 64 || !resp.PreviewCreated || resp.Exif.CameraModel == nil {
		t.Fatalf("unexpected C++ jpeg response: %+v", resp)
	}
}
