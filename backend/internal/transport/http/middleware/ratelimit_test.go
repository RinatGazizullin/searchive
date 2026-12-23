package middleware_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

func TestTokenBucketRateLimiterPerIPAndRefill(t *testing.T) {
	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	var mu sync.Mutex
	clock := func() time.Time {
		mu.Lock()
		defer mu.Unlock()
		return now
	}
	advance := func(d time.Duration) {
		mu.Lock()
		defer mu.Unlock()
		now = now.Add(d)
	}

	limiter := middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
		Rate:     1,
		Burst:    2,
		EntryTTL: time.Minute,
		KeyFunc:  middleware.KeyByUserOrIP,
		Now:      clock,
	})

	handler := limiter.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	send := func(ip string, actor shared.Actor) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "/api/abuse-reports", nil)
		req.RemoteAddr = ip + ":12345"
		if actor.Authenticated {
			req = req.WithContext(shared.WithActor(req.Context(), actor))
		}
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)
		return rec
	}

	if rec := send("192.0.2.1", shared.Actor{}); rec.Code != http.StatusOK {
		t.Fatalf("expected 1st request 200, got %d", rec.Code)
	}
	if rec := send("192.0.2.1", shared.Actor{}); rec.Code != http.StatusOK {
		t.Fatalf("expected 2nd request 200, got %d", rec.Code)
	}
	blocked := send("192.0.2.1", shared.Actor{})
	if blocked.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 3rd request 429, got %d", blocked.Code)
	}
	if blocked.Header().Get("Retry-After") == "" {
		t.Fatal("expected Retry-After header on 429 response")
	}
	var errResp httptransport.ErrorResponse
	if err := json.Unmarshal(blocked.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error body: %v", err)
	}
	if errResp.Error.Code != "RATE_LIMITED" {
		t.Fatalf("expected RATE_LIMITED code, got %q", errResp.Error.Code)
	}

	if rec := send("192.0.2.2", shared.Actor{}); rec.Code != http.StatusOK {
		t.Fatalf("expected different IP to have separate bucket, got %d", rec.Code)
	}

	userActor := shared.Actor{UserID: 42, Authenticated: true}
	if rec := send("192.0.2.1", userActor); rec.Code != http.StatusOK {
		t.Fatalf("expected authenticated user to have separate user bucket, got %d", rec.Code)
	}

	advance(time.Second)
	if rec := send("192.0.2.1", shared.Actor{}); rec.Code != http.StatusOK {
		t.Fatalf("expected refilled bucket to allow request, got %d", rec.Code)
	}

	advance(2 * time.Minute)
	if rec := send("192.0.2.1", shared.Actor{}); rec.Code != http.StatusOK {
		t.Fatalf("expected request after TTL prune to succeed, got %d", rec.Code)
	}
}

func TestTokenBucketRateLimiterForwardedHeadersAndConcurrency(t *testing.T) {
	limiter := middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
		Rate:    0.1,
		Burst:   5,
		KeyFunc: middleware.KeyByIP,
	})

	req := httptest.NewRequest(http.MethodPost, "/api/abuse-reports", nil)
	req.Header.Set("X-Forwarded-For", "198.51.100.7, 10.0.0.1")
	if got := middleware.KeyByIP(req); got != "ip:198.51.100.7" {
		t.Fatalf("expected ip:198.51.100.7, got %q", got)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	allowedCount := 0
	for range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ok, _ := limiter.Allow("ip:198.51.100.99")
			if ok {
				mu.Lock()
				allowedCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if allowedCount != 5 {
		t.Fatalf("expected exactly 5 allowed concurrent requests from burst=5, got %d", allowedCount)
	}
}
