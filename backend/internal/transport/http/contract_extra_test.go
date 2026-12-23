package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appidentity "github.com/RinatGazizullin/searchive/backend/internal/application/identity"
	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	appmod "github.com/RinatGazizullin/searchive/backend/internal/application/moderation"
	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	domainidentity "github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	domainindexing "github.com/RinatGazizullin/searchive/backend/internal/domain/indexing"
	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type multiRoleStubAuth struct{}

func (multiRoleStubAuth) AuthenticateSession(_ context.Context, token string) (shared.Actor, error) {
	switch token {
	case "user-token":
		return shared.Actor{UserID: 10, Username: "alice", SystemRole: shared.SystemRoleUser, SessionID: 100, Authenticated: true}, nil
	case "mod-token":
		return shared.Actor{UserID: 20, Username: "mod", SystemRole: shared.SystemRoleModerator, SessionID: 200, Authenticated: true}, nil
	case "admin-token":
		return shared.Actor{UserID: 30, Username: "admin", SystemRole: shared.SystemRoleAdmin, SessionID: 300, Authenticated: true}, nil
	case "disabled-token":
		return shared.Actor{}, shared.ErrUserDisabled
	default:
		return shared.Actor{}, shared.ErrUnauthorized
	}
}

func TestWriteErrorFullContractMatrix(t *testing.T) {
	nodeID := int64(77)
	exp := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

	cases := []struct {
		name           string
		err            error
		wantStatus     int
		wantCode       string
		wantDetailKeys []string
	}{
		{
			name:           "file_locked_structured",
			err:            &shared.FileLockedError{FileID: 5, LockedBy: 2, LockedByUsername: "bob", ExpiresAt: exp},
			wantStatus:     http.StatusLocked,
			wantCode:       "FILE_LOCKED",
			wantDetailKeys: []string{"file_id", "locked_by", "locked_by_username", "expires_at"},
		},
		{
			name:           "quota_exceeded_structured",
			err:            &shared.QuotaExceededError{OwnerID: 1, Requested: 5000, Available: 1000},
			wantStatus:     http.StatusRequestEntityTooLarge,
			wantCode:       "QUOTA_EXCEEDED",
			wantDetailKeys: []string{"owner_id", "requested", "available"},
		},
		{
			name:           "cooldown_active_structured",
			err:            &shared.CooldownError{RetryAfter: 2 * time.Hour, Until: exp},
			wantStatus:     http.StatusTooManyRequests,
			wantCode:       "COOLDOWN_ACTIVE",
			wantDetailKeys: []string{"retry_after_seconds", "until"},
		},
		{
			name:           "validation_structured",
			err:            &shared.ValidationError{Field: "username", Message: "too long"},
			wantStatus:     http.StatusBadRequest,
			wantCode:       "VALIDATION_ERROR",
			wantDetailKeys: []string{"field"},
		},
		{
			name:           "conflict_structured",
			err:            &shared.ConflictError{Constraint: "uq_app_user_username_lower", Message: "username is already taken"},
			wantStatus:     http.StatusConflict,
			wantCode:       "CONFLICT",
			wantDetailKeys: []string{"constraint"},
		},
		{
			name:           "access_denied_requestable_structured",
			err:            &shared.AccessDeniedRequestableError{ProjectID: 3, NodeID: &nodeID},
			wantStatus:     http.StatusForbidden,
			wantCode:       "ACCESS_DENIED_REQUESTABLE",
			wantDetailKeys: []string{"project_id", "node_id"},
		},
		{name: "unauthorized", err: shared.ErrUnauthorized, wantStatus: http.StatusUnauthorized, wantCode: "UNAUTHORIZED"},
		{name: "forbidden", err: shared.ErrForbidden, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
		{name: "user_disabled", err: shared.ErrUserDisabled, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
		{name: "not_found", err: shared.ErrNotFound, wantStatus: http.StatusNotFound, wantCode: "NOT_FOUND"},
		{name: "conflict_sentinel", err: shared.ErrConflict, wantStatus: http.StatusConflict, wantCode: "CONFLICT"},
		{name: "quota_sentinel", err: shared.ErrQuotaExceeded, wantStatus: http.StatusRequestEntityTooLarge, wantCode: "QUOTA_EXCEEDED"},
		{name: "locked_sentinel", err: shared.ErrFileLocked, wantStatus: http.StatusLocked, wantCode: "FILE_LOCKED"},
		{name: "invalid_transition", err: shared.ErrInvalidTransition, wantStatus: http.StatusConflict, wantCode: "INVALID_STATE"},
		{name: "file_trashed", err: shared.ErrFileTrashed, wantStatus: http.StatusConflict, wantCode: "INVALID_STATE"},
		{name: "hierarchy_cycle", err: shared.ErrHierarchyCycle, wantStatus: http.StatusConflict, wantCode: "INVALID_STATE"},
		{name: "cooldown_sentinel", err: shared.ErrCooldownActive, wantStatus: http.StatusTooManyRequests, wantCode: "COOLDOWN_ACTIVE"},
		{name: "rate_limited", err: shared.ErrRateLimited, wantStatus: http.StatusTooManyRequests, wantCode: "RATE_LIMITED"},
		{name: "storage_unavailable", err: shared.ErrStorageUnavailable, wantStatus: http.StatusServiceUnavailable, wantCode: "STORAGE_UNAVAILABLE"},
		{name: "internal_hides_details", err: errors.New("sql: secret connection string leaked"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			httptransport.WriteError(rec, tc.err)
			if rec.Code != tc.wantStatus {
				t.Fatalf("expected status %d, got %d body=%s", tc.wantStatus, rec.Code, rec.Body.String())
			}
			var body httptransport.ErrorResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("invalid error JSON: %v", err)
			}
			if body.Error.Code != tc.wantCode {
				t.Fatalf("expected code %q, got %q", tc.wantCode, body.Error.Code)
			}
			if tc.name == "internal_hides_details" && body.Error.Message != "internal server error" {
				t.Fatalf("internal error leaked message: %q", body.Error.Message)
			}
			for _, key := range tc.wantDetailKeys {
				if _, ok := body.Error.Details[key]; !ok {
					t.Fatalf("expected detail key %q in %+v", key, body.Error.Details)
				}
			}
		})
	}
}

type stubSearchSvc struct {
	lastInput appindexing.SearchInput
	results   []domainindexing.SearchResult
}

func (s *stubSearchSvc) SearchFiles(_ context.Context, _ shared.Actor, input appindexing.SearchInput) ([]domainindexing.SearchResult, error) {
	s.lastInput = input
	return s.results, nil
}

func (s *stubSearchSvc) DeleteAutoTag(_ context.Context, _ shared.Actor, _ int64, _ string) error {
	return nil
}

type stubQuotaSvc struct{}

func (stubQuotaSvc) GetMyQuota(_ context.Context, _ shared.Actor) (application.QuotaSummary, error) {
	return application.QuotaSummary{TotalCapacity: 2048, UsedBytes: 512, AvailableBytes: 1536}, nil
}
func (stubQuotaSvc) ListMyQuotas(_ context.Context, _ shared.Actor) ([]domainidentity.Quota, error) {
	return []domainidentity.Quota{{ID: 1, UserID: 10, Capacity: 2048}}, nil
}
func (stubQuotaSvc) GambleSlot(_ context.Context, _ shared.Actor) (appidentity.GambleSlotResult, error) {
	return appidentity.GambleSlotResult{Reels: [3]int{4, 4, 4}, Outcome: "win", Won: true, Multiplier: 2.0, PreviousCapacity: 2048, NewCapacity: 4096}, nil
}
func (stubQuotaSvc) GambleRoulette(_ context.Context, _ shared.Actor, _ []int) (appidentity.GambleRouletteResult, error) {
	return appidentity.GambleRouletteResult{Ball: 0, Hit: false, Banned: false}, nil
}
func (stubQuotaSvc) AdminListUserQuotas(_ context.Context, _ shared.Actor, _ int64) (appidentity.AdminUserQuotasResult, error) {
	return appidentity.AdminUserQuotasResult{}, nil
}
func (stubQuotaSvc) AdminSetBaseQuota(_ context.Context, _ shared.Actor, _ int64, _ int64) (appidentity.AdminQuotaUpdateResult, error) {
	return appidentity.AdminQuotaUpdateResult{}, nil
}
func (stubQuotaSvc) AdminAddTemporaryQuota(_ context.Context, _ shared.Actor, _ int64, _ int64, _ time.Time) (domainidentity.Quota, error) {
	return domainidentity.Quota{}, nil
}
func (stubQuotaSvc) AdminDeleteQuota(_ context.Context, _ shared.Actor, _ int64) error { return nil }

type stubModSvc struct{}

func (stubModSvc) CreateReport(_ context.Context, _ shared.Actor, _ appmod.CreateReportInput) (domainmod.Report, error) {
	return domainmod.Report{ID: 1, Reason: domainmod.ReasonSpam, Status: domainmod.StatusPending, CreatedAt: time.Now().UTC()}, nil
}
func (stubModSvc) ListQueue(_ context.Context, _ shared.Actor, _ domainmod.Status, _ *domainmod.Reason, _ shared.Page) ([]domainmod.Report, error) {
	return []domainmod.Report{}, nil
}
func (stubModSvc) ClaimReport(_ context.Context, _ shared.Actor, _ int64) (domainmod.Report, error) {
	return domainmod.Report{}, nil
}
func (stubModSvc) ResolveReport(_ context.Context, _ shared.Actor, _ int64, _ appmod.ResolveReportInput) (domainmod.Report, error) {
	return domainmod.Report{}, nil
}

type stubAdminAuditSvc struct{}

func (stubAdminAuditSvc) ListGlobalActivity(_ context.Context, _ shared.Actor, _ domainactivity.GlobalFilter) ([]domainactivity.Event, error) {
	return []domainactivity.Event{}, nil
}
func (stubAdminAuditSvc) ListAdminLoginAudit(_ context.Context, _ shared.Actor, _ shared.Page) ([]domainactivity.AdminLoginAudit, error) {
	return []domainactivity.AdminLoginAudit{}, nil
}

func TestRouterRBACRateLimitCookieAndQueryValidation(t *testing.T) {
	searchSvc := &stubSearchSvc{}
	router := httptransport.NewRouter(httptransport.RouterDeps{
		SessionAuth: multiRoleStubAuth{},
		AbuseReportLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  0.001,
			Burst: 2,
		}),
		Quota:      httptransport.NewQuotaHandler(stubQuotaSvc{}),
		Search:     httptransport.NewSearchHandler(searchSvc),
		Moderation: httptransport.NewModerationHandler(stubModSvc{}),
		AdminAudit: httptransport.NewAdminAuditHandler(stubAdminAuditSvc{}),
		SPAFS: fstest.MapFS{
			"index.html": {Data: []byte("<html>ok</html>")},
		},
	})

	for _, target := range []struct{ method, path string }{
		{http.MethodGet, "/api/me/quota"},
		{http.MethodGet, "/api/search?q=test"},
		{http.MethodGet, "/api/moderation/reports"},
		{http.MethodGet, "/_admin/api/activity"},
		{http.MethodGet, "/_admin/api/audit/admin-logins"},
	} {
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, httptest.NewRequest(target.method, target.path, nil))
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("%s %s: expected 401 without auth, got %d", target.method, target.path, rec.Code)
		}
	}

	reqQuota := httptest.NewRequest(http.MethodGet, "/api/me/quota", nil)
	reqQuota.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "user-token"})
	recQuota := httptest.NewRecorder()
	router.ServeHTTP(recQuota, reqQuota)
	if recQuota.Code != http.StatusOK {
		t.Fatalf("expected 200 on cookie-authenticated /api/me/quota, got %d %s", recQuota.Code, recQuota.Body.String())
	}
	var quotaResp map[string]any
	if err := json.Unmarshal(recQuota.Body.Bytes(), &quotaResp); err != nil {
		t.Fatalf("invalid quota JSON: %v", err)
	}
	if _, ok := quotaResp["quotas"]; !ok {
		t.Fatalf("expected quotas array in /api/me/quota response: %+v", quotaResp)
	}

	checkStatus := func(token, path string, want int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("token=%s path=%s: expected %d, got %d (%s)", token, path, want, rec.Code, rec.Body.String())
		}
	}
	checkStatus("user-token", "/api/moderation/reports", http.StatusForbidden)
	checkStatus("user-token", "/_admin/api/activity", http.StatusForbidden)
	checkStatus("mod-token", "/api/moderation/reports", http.StatusOK)
	checkStatus("mod-token", "/_admin/api/activity", http.StatusForbidden)
	checkStatus("admin-token", "/api/moderation/reports", http.StatusOK)
	checkStatus("admin-token", "/_admin/api/activity", http.StatusOK)
	checkStatus("admin-token", "/_admin/api/audit/admin-logins", http.StatusOK)

	reqSearch := httptest.NewRequest(http.MethodGet, "/api/search?q=hello&exact=true&tags=a,b&tags=c&limit=25", nil)
	reqSearch.Header.Set("Authorization", "Bearer user-token")
	recSearch := httptest.NewRecorder()
	router.ServeHTTP(recSearch, reqSearch)
	if recSearch.Code != http.StatusOK {
		t.Fatalf("expected 200 on /api/search, got %d %s", recSearch.Code, recSearch.Body.String())
	}
	if !searchSvc.lastInput.Exact || searchSvc.lastInput.Query != "hello" || searchSvc.lastInput.Limit != 25 || len(searchSvc.lastInput.Tags) != 3 {
		t.Fatalf("unexpected parsed SearchInput: %+v", searchSvc.lastInput)
	}
	checkStatus("user-token", "/api/search?q=x&exact=notabool", http.StatusBadRequest)
	checkStatus("user-token", "/api/search?q=x&limit=0", http.StatusBadRequest)
	checkStatus("user-token", "/api/search?q=x&taken_from=bad-date", http.StatusBadRequest)

	for i := 0; i < 3; i++ {
		body := bytes.NewBufferString(`{"project_id":1,"reason":"spam"}`)
		req := httptest.NewRequest(http.MethodPost, "/api/abuse-reports", body)
		req.RemoteAddr = "198.51.100.42:12345"
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		if i < 2 && rec.Code != http.StatusCreated {
			t.Fatalf("attempt %d: expected 201, got %d %s", i+1, rec.Code, rec.Body.String())
		}
		if i == 2 && rec.Code != http.StatusTooManyRequests {
			t.Fatalf("attempt 3: expected 429 rate limited, got %d %s", rec.Code, rec.Body.String())
		}
	}

	recAdmin404 := httptest.NewRecorder()
	router.ServeHTTP(recAdmin404, httptest.NewRequest(http.MethodGet, "/_admin/api/nonexistent", nil))
	if recAdmin404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on unknown /_admin/api path, got %d", recAdmin404.Code)
	}
	recPost404 := httptest.NewRecorder()
	router.ServeHTTP(recPost404, httptest.NewRequest(http.MethodPost, "/some/spa/route", nil))
	if recPost404.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on POST to SPA path, got %d", recPost404.Code)
	}
}
