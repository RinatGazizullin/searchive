package http_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type routerStubAuth struct{}

func (routerStubAuth) AuthenticateSession(_ context.Context, token string) (shared.Actor, error) {
	if token == "admin-token" {
		return shared.Actor{
			UserID:        1,
			Username:      "admin",
			SystemRole:    shared.SystemRoleAdmin,
			Authenticated: true,
		}, nil
	}
	return shared.Actor{}, shared.ErrUnauthorized
}

func TestNewRouterHealthAndSPAFallback(t *testing.T) {
	spa := fstest.MapFS{
		"index.html": {Data: []byte("<html><body>searchive</body></html>")},
		"app.js":     {Data: []byte("console.log('ok');")},
	}

	router := httptransport.NewRouter(httptransport.RouterDeps{
		SessionAuth: routerStubAuth{},
		SPAFS:       spa,
		AccessRequestLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  1,
			Burst: 5,
		}),
		AbuseReportLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  1,
			Burst: 5,
		}),
	})

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on /healthz, got %d", rec.Code)
	}

	recAsset := httptest.NewRecorder()
	router.ServeHTTP(recAsset, httptest.NewRequest(http.MethodGet, "/app.js", nil))
	if recAsset.Code != http.StatusOK || !strings.Contains(recAsset.Body.String(), "console.log") {
		t.Fatalf("expected static asset, got %d %q", recAsset.Code, recAsset.Body.String())
	}

	recSPA := httptest.NewRecorder()
	router.ServeHTTP(recSPA, httptest.NewRequest(http.MethodGet, "/projects/42/files", nil))
	if recSPA.Code != http.StatusOK || !strings.Contains(recSPA.Body.String(), "searchive") {
		t.Fatalf("expected SPA index fallback, got %d %q", recSPA.Code, recSPA.Body.String())
	}

	recAPI := httptest.NewRecorder()
	router.ServeHTTP(recAPI, httptest.NewRequest(http.MethodGet, "/api/does-not-exist", nil))
	if recAPI.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown /api path, got %d", recAPI.Code)
	}
}
