package http_test

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/gorilla/websocket"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appactivity "github.com/RinatGazizullin/searchive/backend/internal/application/activity"
	appcollaboration "github.com/RinatGazizullin/searchive/backend/internal/application/collaboration"
	appidentity "github.com/RinatGazizullin/searchive/backend/internal/application/identity"
	appindexing "github.com/RinatGazizullin/searchive/backend/internal/application/indexing"
	appmoderation "github.com/RinatGazizullin/searchive/backend/internal/application/moderation"
	appstorage "github.com/RinatGazizullin/searchive/backend/internal/application/storage"
	appworkspace "github.com/RinatGazizullin/searchive/backend/internal/application/workspace"
	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/postgres"
	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/security"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

var (
	integrationRouteMu      sync.Mutex
	integrationAllRoutes    = make(map[string]struct{})
	integrationRoutesHit    = make(map[string]int)
	integrationScenariosRun int
)

type statusCaptureWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusCaptureWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (w *statusCaptureWriter) Hijack() (net.Conn, *bufio.ReadWriter, error) {
	hj, ok := w.ResponseWriter.(http.Hijacker)
	if !ok {
		return nil, nil, fmt.Errorf("underlying ResponseWriter does not implement http.Hijacker")
	}
	return hj.Hijack()
}

type integrationSigner struct{}

func (integrationSigner) PresignUpload(_ context.Context, objectKey string, contentLength int64, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{
		URL:       fmt.Sprintf("http://s3.test/put/%s?len=%d", objectKey, contentLength),
		ExpiresAt: time.Now().UTC().Add(ttl),
	}, nil
}

func (integrationSigner) PresignDownload(_ context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{
		URL:       fmt.Sprintf("http://s3.test/get/%s", objectKey),
		ExpiresAt: time.Now().UTC().Add(ttl),
	}, nil
}

func (integrationSigner) PresignDelete(_ context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{
		URL:       fmt.Sprintf("http://s3.test/del/%s", objectKey),
		ExpiresAt: time.Now().UTC().Add(ttl),
	}, nil
}

func (integrationSigner) CopyObject(_ context.Context, _, _ string) error {
	return nil
}

type apiTestHarness struct {
	t           *testing.T
	pool        *pgxpool.Pool
	server      *httptest.Server
	workerSvc   *appindexing.WorkerService
	userIDs     []int64
	projectIDs  []int64
	settingsIDs []int64
	prefix      string
}

func newAPITestHarness(t *testing.T) *apiTestHarness {
	t.Helper()

	dbURL := strings.TrimSpace(os.Getenv("DATABASE_URL"))
	if dbURL == "" {
		t.Skip("DATABASE_URL not set; skipping full-stack Postgres API integration test")
	}
	schema := strings.TrimSpace(os.Getenv("DATABASE_SCHEMA"))
	if schema == "" {
		schema = "searchive"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	pool, err := postgres.NewPool(ctx, dbURL, schema, 4)
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}

	var randBuf [4]byte
	_, _ = rand.Read(randBuf[:])
	prefix := "it" + hex.EncodeToString(randBuf[:])[:6]

	txManager := postgres.NewTxManager(pool)
	hasher := security.NewBcryptHasher(bcrypt.MinCost)
	tokens := security.NewTokenGenerator()
	notifier := appindexing.NewNotifier()
	signer := integrationSigner{}
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	identityRepo := postgres.NewIdentityRepository(pool)
	workspaceRepo := postgres.NewWorkspaceRepository(pool)
	storageRepo := postgres.NewStorageRepository(pool)
	indexingRepo := postgres.NewIndexingRepository(pool)
	collaborationRepo := postgres.NewCollaborationRepository(pool)
	moderationRepo := postgres.NewModerationRepository(pool)
	activityRepo := postgres.NewActivityRepository(pool)

	authzSvc := appworkspace.NewAuthorizationService(workspaceRepo)
	eventHub := appactivity.NewHub(authzSvc)
	activitySvc := appactivity.NewService(activityRepo, authzSvc).WithHub(eventHub)
	identitySvc := appidentity.NewService(identityRepo, txManager, hasher, tokens, activitySvc, appidentity.Config{
		DefaultQuotaBytes: 2 * 1024 * 1024 * 1024,
		SessionTTL:        24 * time.Hour,
	})
	workspaceSvc := appworkspace.NewService(workspaceRepo, authzSvc, activitySvc)
	transferSvc := appworkspace.NewProjectTransferService(workspaceRepo, txManager, identitySvc, signer, tokens, activitySvc)
	storageSvc := appstorage.NewService(appstorage.Dependencies{
		Repo:        storageRepo,
		TxManager:   txManager,
		Access:      authzSvc,
		Signer:      signer,
		QuotaReader: identitySvc,
		Activity:    activitySvc,
		JobNotifier: notifier,
		Config: appstorage.Config{
			UploadTicketTTL: time.Hour,
			DownloadURLTTL:  15 * time.Minute,
			PreviewURLTTL:   15 * time.Minute,
			DefaultLockTTL:  2 * time.Hour,
		},
	})
	workerSvc := appindexing.NewWorkerService(indexingRepo, txManager, signer, notifier, activitySvc, appindexing.WorkerServiceOptions{
		LeaseTTL:      5 * time.Minute,
		PresignURLTTL: 15 * time.Minute,
		PollInterval:  100 * time.Millisecond,
	})
	searchSvc := appindexing.NewSearchService(indexingRepo, txManager, authzSvc, signer, activitySvc, logger)
	adminJobsSvc := appindexing.NewAdminJobsService(indexingRepo, authzSvc, notifier)
	collaborationSvc := appcollaboration.NewService(collaborationRepo, txManager, authzSvc, activitySvc)
	moderationSvc := appmoderation.NewService(moderationRepo, txManager, authzSvc, activitySvc)

	router := httptransport.NewRouter(httptransport.RouterDeps{
		SessionAuth: identitySvc,
		AccessRequestLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  100,
			Burst: 100,
		}),
		AbuseReportLimit: middleware.NewTokenBucketLimiter(middleware.RateLimiterConfig{
			Rate:  100,
			Burst: 100,
		}),
		Auth:        httptransport.NewAuthHandler(identitySvc, false),
		Users:       httptransport.NewUsersHandler(identitySvc, false),
		Quota:       httptransport.NewQuotaHandler(identitySvc),
		Projects:    httptransport.NewProjectsHandler(workspaceSvc, transferSvc),
		Files:       httptransport.NewFilesHandler(storageSvc),
		Uploads:     httptransport.NewUploadsHandler(storageSvc),
		Versions:    httptransport.NewVersionsHandler(storageSvc),
		Locks:       httptransport.NewLocksHandler(storageSvc),
		Search:      httptransport.NewSearchHandler(searchSvc),
		AdminJobs:   httptransport.NewAdminJobsHandler(adminJobsSvc),
		Invitations: httptransport.NewInvitationsHandler(collaborationSvc),
		Requests:    httptransport.NewRequestsHandler(collaborationSvc),
		Comments:    httptransport.NewCommentsHandler(collaborationSvc),
		Moderation:  httptransport.NewModerationHandler(moderationSvc),
		Activity:    httptransport.NewActivityHandler(activitySvc),
		AdminAudit:  httptransport.NewAdminAuditHandler(activitySvc),
		WS:          httptransport.NewWSHandler(eventHub),
	})

	_ = chi.Walk(router, func(method, route string, _ http.Handler, _ ...func(http.Handler) http.Handler) error {
		integrationRouteMu.Lock()
		integrationAllRoutes[method+" "+route] = struct{}{}
		integrationRouteMu.Unlock()
		return nil
	})

	wrapped := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rctx := chi.NewRouteContext()
		req := r.WithContext(context.WithValue(r.Context(), chi.RouteCtxKey, rctx))
		cw := &statusCaptureWriter{ResponseWriter: w, status: http.StatusOK}
		router.ServeHTTP(cw, req)
		if pat := rctx.RoutePattern(); pat != "" {
			integrationRouteMu.Lock()
			integrationRoutesHit[r.Method+" "+pat]++
			integrationRouteMu.Unlock()
		}
		if cw.status >= http.StatusInternalServerError {
			t.Errorf("unexpected %d server error on %s %s", cw.status, r.Method, r.URL.RequestURI())
		}
	})

	integrationRouteMu.Lock()
	integrationScenariosRun++
	integrationRouteMu.Unlock()

	srv := httptest.NewServer(wrapped)
	h := &apiTestHarness{
		t:         t,
		pool:      pool,
		server:    srv,
		workerSvc: workerSvc,
		prefix:    prefix,
	}

	t.Cleanup(func() {
		srv.Close()
		cleanCtx, cleanCancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cleanCancel()

		var blobKeys []string
		if len(h.userIDs) > 0 {
			rows, qErr := pool.Query(cleanCtx, `SELECT settings_id FROM app_user WHERE id = ANY($1) AND settings_id IS NOT NULL`, h.userIDs)
			if qErr == nil {
				for rows.Next() {
					var sid int64
					if scanErr := rows.Scan(&sid); scanErr == nil {
						h.settingsIDs = append(h.settingsIDs, sid)
					}
				}
				rows.Close()
			}
			bRows, bErr := pool.Query(cleanCtx, `SELECT object_key FROM blob WHERE owner_id = ANY($1)`, h.userIDs)
			if bErr == nil {
				for bRows.Next() {
					var key string
					if scanErr := bRows.Scan(&key); scanErr == nil {
						blobKeys = append(blobKeys, key)
					}
				}
				bRows.Close()
			}
		}

		if len(h.userIDs) > 0 {
			pRows, pErr := pool.Query(cleanCtx, `SELECT id FROM project WHERE owner_id = ANY($1)`, h.userIDs)
			if pErr == nil {
				for pRows.Next() {
					var pid int64
					if scanErr := pRows.Scan(&pid); scanErr == nil {
						h.projectIDs = append(h.projectIDs, pid)
					}
				}
				pRows.Close()
			}
		}

		if len(h.userIDs) > 0 || len(h.projectIDs) > 0 {
			if _, execErr := pool.Exec(cleanCtx, `
				DELETE FROM abuse_report
				WHERE reporter_id = ANY($1)
				   OR moderator_id = ANY($1)
				   OR project_id = ANY($2)`, h.userIDs, h.projectIDs); execErr != nil {
				t.Errorf("cleanup abuse_report: %v", execErr)
			}
			if _, execErr := pool.Exec(cleanCtx, `
				DELETE FROM activity_log
				WHERE user_id = ANY($1)
				   OR project_id = ANY($2)
				   OR target_user_ids && $1::BIGINT[]
				   OR details::text LIKE $3`, h.userIDs, h.projectIDs, "%"+h.prefix+"%"); execErr != nil {
				t.Errorf("cleanup activity_log: %v", execErr)
			}
		}

		if len(h.projectIDs) > 0 {
			if _, execErr := pool.Exec(cleanCtx, `DELETE FROM project WHERE id = ANY($1)`, h.projectIDs); execErr != nil {
				t.Errorf("cleanup project: %v", execErr)
			}
		}

		if len(h.userIDs) > 0 {
			if _, execErr := pool.Exec(cleanCtx, `DELETE FROM app_user WHERE id = ANY($1)`, h.userIDs); execErr != nil {
				t.Errorf("cleanup app_user: %v", execErr)
			}
		}

		if len(blobKeys) > 0 {
			if _, execErr := pool.Exec(cleanCtx, `DELETE FROM processing_job WHERE target_object_key = ANY($1)`, blobKeys); execErr != nil {
				t.Errorf("cleanup processing_job: %v", execErr)
			}
		}

		if len(h.settingsIDs) > 0 {
			if _, execErr := pool.Exec(cleanCtx, `DELETE FROM settings WHERE id = ANY($1)`, h.settingsIDs); execErr != nil {
				t.Errorf("cleanup settings: %v", execErr)
			}
		}

		if len(h.userIDs) > 0 {
			var remUsers int
			if qErr := pool.QueryRow(cleanCtx, `SELECT count(*) FROM app_user WHERE id = ANY($1)`, h.userIDs).Scan(&remUsers); qErr != nil || remUsers != 0 {
				t.Errorf("cleanup verification failed: remaining test users=%d err=%v", remUsers, qErr)
			}
		}
		if len(h.projectIDs) > 0 {
			var remProjects int
			if qErr := pool.QueryRow(cleanCtx, `SELECT count(*) FROM project WHERE id = ANY($1)`, h.projectIDs).Scan(&remProjects); qErr != nil || remProjects != 0 {
				t.Errorf("cleanup verification failed: remaining test projects=%d err=%v", remProjects, qErr)
			}
		}

		pool.Close()
	})

	return h
}

func (h *apiTestHarness) uname(suffix string) string {
	name := h.prefix + "_" + suffix
	if len(name) > 20 {
		name = name[:20]
	}
	return name
}

func (h *apiTestHarness) doJSON(method, path, token string, payload any) (*http.Response, []byte) {
	h.t.Helper()
	var body io.Reader
	if payload != nil {
		raw, err := json.Marshal(payload)
		if err != nil {
			h.t.Fatalf("marshal payload: %v", err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, h.server.URL+path, body)
	if err != nil {
		h.t.Fatalf("new request: %v", err)
	}
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		h.t.Fatalf("%s %s failed: %v", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		h.t.Fatalf("read response body: %v", err)
	}
	return resp, respBody
}

func (h *apiTestHarness) registerUser(suffix, password string) (int64, string, string) {
	h.t.Helper()
	username := h.uname(suffix)
	resp, raw := h.doJSON(http.MethodPost, "/api/auth/register", "", map[string]any{
		"username":   username,
		"password":   password,
		"first_name": "Test",
	})
	if resp.StatusCode != http.StatusCreated {
		h.t.Fatalf("register %s failed: status=%d body=%s", username, resp.StatusCode, string(raw))
	}
	var out struct {
		User struct {
			ID       int64  `json:"id"`
			Username string `json:"username"`
		} `json:"user"`
		Token string `json:"token"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		h.t.Fatalf("unmarshal register: %v", err)
	}
	h.userIDs = append(h.userIDs, out.User.ID)
	return out.User.ID, out.User.Username, out.Token
}

func (h *apiTestHarness) createProject(token, name, projectType string) int64 {
	h.t.Helper()
	resp, raw := h.doJSON(http.MethodPost, "/api/projects", token, map[string]any{
		"name":         name,
		"project_type": projectType,
	})
	if resp.StatusCode != http.StatusCreated {
		h.t.Fatalf("create project %s failed: status=%d body=%s", name, resp.StatusCode, string(raw))
	}
	var out struct {
		ID int64 `json:"id"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		h.t.Fatalf("unmarshal project: %v", err)
	}
	h.projectIDs = append(h.projectIDs, out.ID)
	return out.ID
}

func (h *apiTestHarness) uploadFile(token string, projectID int64, parentID, targetFileID *int64, name string, size int64, mimeType string) (int64, int64) {
	h.t.Helper()
	initBody := map[string]any{
		"file_name": name,
		"size":      size,
	}
	if parentID != nil {
		initBody["parent_id"] = *parentID
	}
	if targetFileID != nil {
		initBody["target_file_id"] = *targetFileID
	}
	resp, raw := h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/uploads", projectID), token, initBody)
	if resp.StatusCode != http.StatusCreated {
		h.t.Fatalf("init upload %s failed: status=%d body=%s", name, resp.StatusCode, string(raw))
	}
	var initOut struct {
		TicketID int64 `json:"ticket_id"`
	}
	if err := json.Unmarshal(raw, &initOut); err != nil {
		h.t.Fatalf("unmarshal init upload: %v", err)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/uploads/%d/complete", initOut.TicketID), token, map[string]any{
		"mime_type": mimeType,
	})
	if resp.StatusCode != http.StatusCreated {
		h.t.Fatalf("complete upload %s failed: status=%d body=%s", name, resp.StatusCode, string(raw))
	}
	var compOut struct {
		File struct {
			ID int64 `json:"id"`
		} `json:"file"`
		Snapshot struct {
			ID int64 `json:"id"`
		} `json:"snapshot"`
	}
	if err := json.Unmarshal(raw, &compOut); err != nil {
		h.t.Fatalf("unmarshal complete upload: %v", err)
	}
	return compOut.File.ID, compOut.Snapshot.ID
}

func TestAPIIntegration_AuthProfileSessionsSettingsAndQuotas(t *testing.T) {
	h := newAPITestHarness(t)

	resp, _ := h.doJSON(http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": strings.Repeat("u", 21),
		"password": "password123",
	})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for 21-char username, got %d", resp.StatusCode)
	}

	userID, username, token1 := h.registerUser("auth", "password123")

	resp, raw := h.doJSON(http.MethodPost, "/api/auth/register", "", map[string]any{
		"username": strings.ToUpper(username),
		"password": "password123",
	})
	if resp.StatusCode != http.StatusConflict {
		t.Fatalf("expected 409 for duplicate username, got %d body=%s", resp.StatusCode, string(raw))
	}
	if strings.Contains(string(raw), `"message":"uq_`) {
		t.Fatalf("expected human-readable conflict message, got %s", string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, "/api/me", token1, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/me failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, _ = h.doJSON(http.MethodPatch, "/api/me/profile", token1, map[string]any{
		"first_name":  "Rinat",
		"second_name": "Dev",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PATCH /api/me/profile failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodPatch, "/api/me/settings", token1, map[string]any{"theme": "dark", "palette": "emerald"})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"theme":"dark"`) || !strings.Contains(string(raw), `"palette":"emerald"`) {
		t.Fatalf("PATCH /api/me/settings failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, "/api/me/quota", token1, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/me/quota failed: %d %s", resp.StatusCode, string(raw))
	}
	var quotaOut struct {
		TotalCapacity int64 `json:"total_capacity"`
		Quotas        []struct {
			ID       int64 `json:"id"`
			Capacity int64 `json:"capacity"`
		} `json:"quotas"`
	}
	if err := json.Unmarshal(raw, &quotaOut); err != nil {
		t.Fatalf("unmarshal quota: %v", err)
	}
	if quotaOut.TotalCapacity != 2*1024*1024*1024 || len(quotaOut.Quotas) != 1 {
		t.Fatalf("unexpected initial quota: %+v", quotaOut)
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": username,
		"password": "password123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("second login failed: %d %s", resp.StatusCode, string(raw))
	}
	var login2 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &login2)

	resp, raw = h.doJSON(http.MethodGet, "/api/me/sessions", token1, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list sessions failed: %d", resp.StatusCode)
	}
	var sessions []struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &sessions)
	if len(sessions) != 2 {
		t.Fatalf("expected 2 active sessions for user %d, got %d", userID, len(sessions))
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/me/password", token1, map[string]any{
		"current_password": "password123",
		"new_password":     "newpassword456",
	})
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("change password failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodGet, "/api/me", token1, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on revoked token1, got %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodGet, "/api/me", login2.Token, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 on revoked token2, got %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": username,
		"password": "newpassword456",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login with new password failed: %d %s", resp.StatusCode, string(raw))
	}
	var login3 struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &login3)
	resp, _ = h.doJSON(http.MethodPost, "/api/auth/logout", login3.Token, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodGet, "/api/me", login3.Token, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 after logout, got %d", resp.StatusCode)
	}
}

func TestAPIIntegration_ProjectsScopesInvitationsAndNodeRoleOverride(t *testing.T) {
	h := newAPITestHarness(t)

	_, _, ownerTok := h.registerUser("own", "password123")
	memberID, _, memberTok := h.registerUser("mem", "password123")

	privID := h.createProject(ownerTok, "Priv_"+h.prefix, "private")
	pubID := h.createProject(ownerTok, "Pub_"+h.prefix, "public")

	for _, tok := range []string{"", memberTok} {
		resp, raw := h.doJSON(http.MethodGet, "/api/projects?scope=public&limit=200", tok, nil)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("GET /api/projects?scope=public failed: %d %s", resp.StatusCode, string(raw))
		}
		var list []struct {
			ID int64 `json:"id"`
		}
		_ = json.Unmarshal(raw, &list)
		foundPub, foundPriv := false, false
		for _, p := range list {
			if p.ID == pubID {
				foundPub = true
			}
			if p.ID == privID {
				foundPriv = true
			}
		}
		if !foundPub || foundPriv {
			t.Fatalf("public scope mismatch: foundPub=%v foundPriv=%v", foundPub, foundPriv)
		}
	}

	resp, raw := h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d", privID), memberTok, nil)
	if resp.StatusCode != http.StatusForbidden || !strings.Contains(string(raw), "ACCESS_DENIED_REQUESTABLE") {
		t.Fatalf("expected 403 ACCESS_DENIED_REQUESTABLE, got %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/invitations", privID), ownerTok, map[string]any{
		"invitee_id": memberID,
		"role":       "viewer",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create invitation failed: %d %s", resp.StatusCode, string(raw))
	}
	var inv struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv)

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/invitations/%d/accept", inv.ID), memberTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("accept invitation failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, "/api/projects?scope=member", memberTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Priv_"+h.prefix) {
		t.Fatalf("expected private project in scope=member, got %d %s", resp.StatusCode, string(raw))
	}

	fileID, _ := h.uploadFile(ownerTok, privID, nil, nil, "spec.txt", 128, "text/plain")
	resp, raw = h.doJSON(http.MethodPut, fmt.Sprintf("/api/nodes/%d/roles/%d", fileID, memberID), ownerTok, map[string]any{
		"role_type": "redactor",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("grant node role failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/nodes/%d", fileID), memberTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"effective_role":"redactor"`) {
		t.Fatalf("expected effective_role redactor on node, got %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, "/api/shared-nodes", memberTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"spec.txt"`) {
		t.Fatalf("expected spec.txt in /api/shared-nodes, got %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/nodes/%d", fileID), memberTok, map[string]any{
		"name": "spec-renamed.txt",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected node redactor to rename file despite project viewer role, got %d %s", resp.StatusCode, string(raw))
	}

	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/nodes/%d/roles/%d", fileID, memberID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("revoke node role failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/nodes/%d", fileID), memberTok, map[string]any{
		"name": "should-fail.txt",
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 after revoking node redactor role, got %d", resp.StatusCode)
	}
}

func TestAPIIntegration_FilesVersionsLocksTrashAndActivityActorTracking(t *testing.T) {
	h := newAPITestHarness(t)

	ownerID, ownerName, ownerTok := h.registerUser("fown", "password123")
	editorID, _, editorTok := h.registerUser("fed", "password123")

	projID := h.createProject(ownerTok, "Files_"+h.prefix, "private")

	resp, raw := h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/invitations", projID), ownerTok, map[string]any{
		"invitee_id": editorID,
		"role":       "redactor",
	})
	var inv struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("invite failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/invitations/%d/accept", inv.ID), editorTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("accept failed: %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/folders", projID), ownerTok, map[string]any{"name": "FolderA"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create folder failed: %d %s", resp.StatusCode, string(raw))
	}
	var folder struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &folder)

	fileID, v1SnapID := h.uploadFile(ownerTok, projID, nil, nil, "report.pdf", 1024, "application/pdf")
	_, v2SnapID := h.uploadFile(editorTok, projID, nil, &fileID, "report.pdf", 2048, "application/pdf")
	if v1SnapID == v2SnapID {
		t.Fatal("expected distinct snapshot IDs for v1 and v2")
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/files/%d/versions", fileID), editorTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list versions failed: %d %s", resp.StatusCode, string(raw))
	}
	var versions []struct {
		Version int32 `json:"version"`
	}
	_ = json.Unmarshal(raw, &versions)
	if len(versions) != 2 || versions[0].Version != 2 {
		t.Fatalf("unexpected versions: %+v", versions)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/files/%d/versions/%d/restore", fileID, v1SnapID), editorTok, nil)
	if resp.StatusCode != http.StatusCreated || !strings.Contains(string(raw), `"version":3`) {
		t.Fatalf("restore version failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/files/%d/download", fileID), editorTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "http://s3.test/get/") {
		t.Fatalf("download url failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/files/%d/lock", fileID), editorTok, map[string]any{"ttl_seconds": 3600})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("acquire lock failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/nodes/%d", fileID), ownerTok, map[string]any{
		"move_parent": true,
		"parent_id":   folder.ID,
	})
	if resp.StatusCode != http.StatusLocked || !strings.Contains(string(raw), "FILE_LOCKED") {
		t.Fatalf("expected 423 FILE_LOCKED, got %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/files/%d/lock?force=true", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("force release lock failed: %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/nodes/%d", fileID), ownerTok, map[string]any{
		"move_parent": true,
		"parent_id":   folder.ID,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("move file failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/nodes/%d/tags", fileID), ownerTok, map[string]any{"tag": "finance"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("add tag failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/nodes/%d/tags/finance", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("remove tag failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/nodes/%d/trash", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("trash file failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d/trash", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"report.pdf"`) {
		t.Fatalf("list trash failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/nodes/%d/restore", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("restore file failed: %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/files/%d/activity", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("list file activity failed: %d %s", resp.StatusCode, string(raw))
	}
	var events []struct {
		Action        string  `json:"action"`
		UserID        *int64  `json:"user_id"`
		ActorUsername *string `json:"actor_username"`
	}
	if err := json.Unmarshal(raw, &events); err != nil {
		t.Fatalf("unmarshal activity: %v", err)
	}
	checked := map[string]bool{"file.moved": false, "file.trashed": false, "file.restored": false}
	for _, ev := range events {
		if _, wanted := checked[ev.Action]; wanted {
			if ev.UserID == nil || *ev.UserID != ownerID || ev.ActorUsername == nil || *ev.ActorUsername != ownerName {
				t.Fatalf("action %s missing real actor: user_id=%v username=%v", ev.Action, ev.UserID, ev.ActorUsername)
			}
			checked[ev.Action] = true
		}
	}
	for action, seen := range checked {
		if !seen {
			t.Fatalf("expected activity event %q in file activity log, got %+v", action, events)
		}
	}
}

func TestAPIIntegration_SmartSearchExactAndSubstringModes(t *testing.T) {
	h := newAPITestHarness(t)
	ctx := context.Background()

	_, _, ownerTok := h.registerUser("sown", "password123")
	_, _, outsiderTok := h.registerUser("sout", "password123")

	projID := h.createProject(ownerTok, "Search_"+h.prefix, "private")
	fileID, snapID := h.uploadFile(ownerTok, projID, nil, nil, "story_"+h.prefix+".txt", 512, "text/plain")

	var jobID int64
	if err := h.pool.QueryRow(ctx, `SELECT id FROM processing_job WHERE snapshot_id = $1 ORDER BY id DESC LIMIT 1`, snapID).Scan(&jobID); err != nil {
		t.Fatalf("query processing job for snapshot %d: %v", snapID, err)
	}
	if _, err := h.pool.Exec(ctx, `UPDATE processing_job SET status = 'acquired', acquired_at = now(), lease_expires_at = now() + interval '5 minutes' WHERE id = $1`, jobID); err != nil {
		t.Fatalf("acquire test job: %v", err)
	}

	cam := "Sony A7IV"
	sha := strings.Repeat("a", 58) + h.prefix[2:]
	out, err := h.workerSvc.PublishResult(ctx, appindexing.PublishResultInput{
		JobID:           jobID,
		Success:         true,
		SHA256:          sha,
		ActualSize:      512,
		PreviewUploaded: true,
		SnippetText:     "Тут был заяц и документ " + h.prefix,
		FullText:        "Тут был заяц и документ " + h.prefix,
		AutoTags:        []string{"rabbit_" + h.prefix, "forest"},
		CameraModel:     &cam,
	})
	if err != nil || !out.Accepted {
		t.Fatalf("PublishResult failed: out=%+v err=%v", out, err)
	}

	resp, raw := h.doJSON(http.MethodGet, fmt.Sprintf("/api/nodes/%d", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"processing_status":"done"`) || !strings.Contains(string(raw), "Sony A7IV") {
		t.Fatalf("unexpected indexed node details: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/files/%d/preview", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "http://s3.test/get/") {
		t.Fatalf("GET /api/files/%d/preview failed: %d %s", fileID, resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d/nodes", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"processing_status":"done"`) || !strings.Contains(string(raw), `"size":512`) {
		t.Fatalf("unexpected folder listing enrichment: %d %s", resp.StatusCode, string(raw))
	}

	hasFile := func(tok, qs string) bool {
		t.Helper()
		r, body := h.doJSON(http.MethodGet, "/api/search?"+qs, tok, nil)
		if r.StatusCode != http.StatusOK {
			t.Fatalf("search %q failed: %d %s", qs, r.StatusCode, string(body))
		}
		var results []struct {
			FileID int64 `json:"file_id"`
		}
		if err := json.Unmarshal(body, &results); err != nil {
			t.Fatalf("unmarshal search results: %v", err)
		}
		for _, item := range results {
			if item.FileID == fileID {
				return true
			}
		}
		return false
	}

	if !hasFile(ownerTok, "q=%D0%B1%D1%8B%D0%BB&exact=true") {
		t.Fatal("expected exact=true search for 'был' to find file")
	}
	if hasFile(ownerTok, "q=%D0%B1%D1%8B&exact=true") {
		t.Fatal("expected exact=true search for partial word 'бы' NOT to find file")
	}

	if !hasFile(ownerTok, "q=%D0%B1%D1%8B&exact=false") {
		t.Fatal("expected exact=false search for 'бы' to find file")
	}
	if !hasFile(ownerTok, "q=%D1%8F&exact=false") {
		t.Fatal("expected exact=false single-letter search for 'я' to find file")
	}

	if hasFile(outsiderTok, "q="+h.prefix+"&exact=false") {
		t.Fatal("RBAC breach: outsider found private file in /api/search")
	}

	if !hasFile(ownerTok, "tags=rabbit_"+h.prefix) {
		t.Fatal("expected tag filter to find file")
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/files/%d/auto-tags/rabbit_%s", fileID, h.prefix), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete auto-tag failed: %d", resp.StatusCode)
	}
	if hasFile(ownerTok, "tags=rabbit_"+h.prefix) {
		t.Fatal("expected deleted auto-tag to stop matching")
	}
}

func TestAPIIntegration_CommentsModerationAdminAuditAndTransfer(t *testing.T) {
	h := newAPITestHarness(t)
	ctx := context.Background()

	_, _, ownerTok := h.registerUser("cown", "password123")
	user2ID, _, user2Tok := h.registerUser("cu2", "password123")
	adminID, adminName, _ := h.registerUser("cadm", "password123")

	if _, err := h.pool.Exec(ctx, `UPDATE app_user SET system_role = 'admin' WHERE id = $1`, adminID); err != nil {
		t.Fatalf("promote admin: %v", err)
	}
	resp, raw := h.doJSON(http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": adminName,
		"password": "password123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin login via /api/auth/login failed: %d %s", resp.StatusCode, string(raw))
	}
	var admLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &admLogin)
	adminTok := admLogin.Token

	resp, raw = h.doJSON(http.MethodGet, "/_admin/api/audit/admin-logins", adminTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), adminName) {
		t.Fatalf("expected admin login in audit log, got %d %s", resp.StatusCode, string(raw))
	}

	projID := h.createProject(ownerTok, "Collab_"+h.prefix, "public")
	fileID, snapID := h.uploadFile(ownerTok, projID, nil, nil, "guide.md", 256, "text/markdown")

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/invitations", projID), ownerTok, map[string]any{
		"invitee_id": user2ID,
		"role":       "comment",
	})
	var inv struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv)
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("invite failed: %d %s", resp.StatusCode, string(raw))
	}
	_, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/invitations/%d/accept", inv.ID), user2Tok, nil)

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/snapshots/%d/comments", snapID), user2Tok, map[string]any{
		"content": "First review note",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create comment failed: %d %s", resp.StatusCode, string(raw))
	}
	var comment struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &comment)

	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/comments/%d", comment.ID), user2Tok, map[string]any{
		"content": "Edited review note",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Edited review note") {
		t.Fatalf("update comment failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/files/%d/comments", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Edited review note") {
		t.Fatalf("list file comments failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/comments/%d", comment.ID), user2Tok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete comment failed: %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/abuse-reports", user2Tok, map[string]any{
		"file_id": fileID,
		"reason":  "spam",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create abuse report failed: %d %s", resp.StatusCode, string(raw))
	}
	var report struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &report)

	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/claim", report.ID), adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("claim abuse report failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", report.ID), adminTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"content_removed"},
		"resolution":         "Removed spam file",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("resolve abuse report failed: %d %s", resp.StatusCode, string(raw))
	}

	_, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/nodes/%d/restore", fileID), ownerTok, nil)
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/ownership-transfers", projID), ownerTok, map[string]any{
		"to_user_id": user2ID,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create ownership transfer failed: %d %s", resp.StatusCode, string(raw))
	}
	var transfer struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &transfer)

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/ownership-transfers/%d/accept", transfer.ID), user2Tok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"status":"accepted"`) {
		t.Fatalf("accept ownership transfer failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d", projID), user2Tok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"owner_id":%d`, user2ID)) {
		t.Fatalf("expected user2 to own project after transfer, got %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/_admin/api/users/%d/disabled", user2ID), adminTok, map[string]any{
		"is_disabled": true,
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin disable user2 failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodGet, "/api/me", user2Tok, nil)
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("expected 401 for disabled user2 session, got %d", resp.StatusCode)
	}
}

func TestAPIIntegration_AccessRequestCooldownApproveAndSyncFeed(t *testing.T) {
	h := newAPITestHarness(t)

	_, _, ownerTok := h.registerUser("arown", "password123")
	_, _, reqTok := h.registerUser("arreq", "password123")

	since := time.Now().UTC().Add(-time.Minute).Format(time.RFC3339Nano)
	projID := h.createProject(ownerTok, "AR_"+h.prefix, "private")
	fileID, _ := h.uploadFile(ownerTok, projID, nil, nil, "secret.txt", 64, "text/plain")

	resp, raw := h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/access-requests", projID), reqTok, map[string]any{
		"message": "Please grant read access",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project access request failed: %d %s", resp.StatusCode, string(raw))
	}
	var ar struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &ar)

	resp, raw = h.doJSON(http.MethodGet, "/api/access-requests", reqTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Please grant read access") {
		t.Fatalf("list my access requests failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d/access-requests", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Please grant read access") {
		t.Fatalf("list project access requests failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/access-requests/%d/decline", ar.ID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("decline access request failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/access-requests", projID), reqTok, map[string]any{
		"message": "Retry immediately",
	})
	if resp.StatusCode != http.StatusTooManyRequests || !strings.Contains(string(raw), "COOLDOWN_ACTIVE") {
		t.Fatalf("expected 429 COOLDOWN_ACTIVE on immediate retry, got %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/access-requests", projID), reqTok, map[string]any{
		"node_id": fileID,
		"message": "Need file access",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create node access request failed: %d %s", resp.StatusCode, string(raw))
	}
	var nodeAR struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &nodeAR)

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/access-requests/%d/approve", nodeAR.ID), ownerTok, map[string]any{
		"granted_role": "comment",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("approve node access request failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/nodes/%d", fileID), reqTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"effective_role":"comment"`) {
		t.Fatalf("expected effective_role comment after approval, got %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodGet, "/api/sync?since="+since, reqTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/sync failed: %d %s", resp.StatusCode, string(raw))
	}
	var feed1 struct {
		UnreadCount int `json:"unread_count"`
		Events      []struct {
			Action string `json:"action"`
		} `json:"events"`
	}
	_ = json.Unmarshal(raw, &feed1)
	if feed1.UnreadCount < 1 || len(feed1.Events) < 1 {
		t.Fatalf("expected unread notifications in sync feed, got %+v", feed1)
	}

	futureRead := time.Now().UTC().Add(time.Minute).Format(time.RFC3339)
	resp, _ = h.doJSON(http.MethodPost, "/api/me/notifications/read", reqTok, map[string]any{"read_at": futureRead})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("mark notifications read failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodGet, "/api/sync?since="+since, reqTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/sync failed: %d %s", resp.StatusCode, string(raw))
	}
	var feed2 struct {
		UnreadCount int `json:"unread_count"`
	}
	_ = json.Unmarshal(raw, &feed2)
	if feed2.UnreadCount != 0 {
		t.Fatalf("expected unread_count=0 after marking read, got %d", feed2.UnreadCount)
	}
}

func TestAPIIntegration_AdminQuotasJobsAndUserSearch(t *testing.T) {
	h := newAPITestHarness(t)
	ctx := context.Background()

	adminID, adminName, _ := h.registerUser("qadm", "password123")
	userID, userName, userTok := h.registerUser("qusr", "password123")

	if _, err := h.pool.Exec(ctx, `UPDATE app_user SET system_role = 'admin' WHERE id = $1`, adminID); err != nil {
		t.Fatalf("promote admin: %v", err)
	}
	resp, raw := h.doJSON(http.MethodPost, "/_admin/api/login", "", map[string]any{
		"username": adminName,
		"password": "password123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin panel login failed: %d %s", resp.StatusCode, string(raw))
	}
	var loginOut struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &loginOut)
	adminTok := loginOut.Token

	resp, raw = h.doJSON(http.MethodGet, "/api/users/search?q=@"+userName, userTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), userName) {
		t.Fatalf("user search failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/_admin/api/users/%d/role", userID), adminTok, map[string]any{"system_role": "moderator"})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"system_role":"moderator"`) {
		t.Fatalf("admin role update failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPut, fmt.Sprintf("/_admin/api/users/%d/quotas/base", userID), adminTok, map[string]any{"capacity": 4 * 1024 * 1024 * 1024})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin base quota update failed: %d %s", resp.StatusCode, string(raw))
	}
	exp := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/_admin/api/users/%d/quotas/temporary", userID), adminTok, map[string]any{
		"capacity":   1024 * 1024 * 1024,
		"expires_at": exp,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("admin add temporary quota failed: %d %s", resp.StatusCode, string(raw))
	}
	var tempQ struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &tempQ)

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/_admin/api/users/%d/quotas", userID), adminTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"total_capacity":%d`, 5*1024*1024*1024)) {
		t.Fatalf("admin list quotas failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/_admin/api/quotas/%d", tempQ.ID), adminTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("admin delete quota failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodGet, "/_admin/api/activity?limit=10", adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin global activity failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodGet, "/_admin/api/jobs?limit=10", adminTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin jobs list failed: %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/me/gamble/slot", userTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"outcome"`) {
		t.Fatalf("slot endpoint failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodPost, "/api/me/gamble/roulette", userTok, map[string]any{"numbers": []int{1, 2, 3}})
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid roulette count, got %d", resp.StatusCode)
	}
}

func TestAPIIntegration_ModerationNodeSharedReportModeratorReadAndBanGuards(t *testing.T) {
	h := newAPITestHarness(t)
	ctx := context.Background()

	_, _, ownerTok := h.registerUser("mown", "password123")
	sharedUserID, _, sharedUserTok := h.registerUser("msh", "password123")
	modID, modName, _ := h.registerUser("mmod", "password123")
	adminID, adminName, _ := h.registerUser("madm", "password123")

	if _, err := h.pool.Exec(ctx, `UPDATE app_user SET system_role = 'moderator' WHERE id = $1`, modID); err != nil {
		t.Fatalf("promote mod: %v", err)
	}
	if _, err := h.pool.Exec(ctx, `UPDATE app_user SET system_role = 'admin' WHERE id = $1`, adminID); err != nil {
		t.Fatalf("promote admin: %v", err)
	}

	login := func(username string) string {
		r, body := h.doJSON(http.MethodPost, "/api/auth/login", "", map[string]any{"username": username, "password": "password123"})
		if r.StatusCode != http.StatusOK {
			t.Fatalf("login %s failed: %d %s", username, r.StatusCode, string(body))
		}
		var out struct {
			Token string `json:"token"`
		}
		_ = json.Unmarshal(body, &out)
		return out.Token
	}
	modTok := login(modName)
	adminTok := login(adminName)

	privProjID := h.createProject(ownerTok, "ModPriv_"+h.prefix, "private")
	cleanPrivProjID := h.createProject(ownerTok, "ModClean_"+h.prefix, "private")
	fileID, _ := h.uploadFile(ownerTok, privProjID, nil, nil, "shared-abuse.txt", 128, "text/plain")

	resp, raw := h.doJSON(http.MethodPut, fmt.Sprintf("/api/nodes/%d/roles/%d", fileID, sharedUserID), ownerTok, map[string]any{
		"role_type": "viewer",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("grant node viewer role failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/abuse-reports", sharedUserTok, map[string]any{
		"project_id": privProjID,
		"reason":     "spam",
	})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 reporting private project without project role, got %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPost, "/api/abuse-reports", sharedUserTok, map[string]any{
		"file_id": fileID,
		"reason":  "spam",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 reporting node-shared private file, got %d %s", resp.StatusCode, string(raw))
	}
	var fileRep struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &fileRep)

	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/nodes/%d", fileID), modTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"effective_role":"viewer"`) {
		t.Fatalf("expected moderator to read reported private file as viewer, got %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d", privProjID), modTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"effective_role":"viewer"`) {
		t.Fatalf("expected moderator to read reported private project as viewer, got %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d", cleanPrivProjID), modTok, nil)
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for moderator on unreported private project, got %d", resp.StatusCode)
	}

	adminProjID := h.createProject(adminTok, "AdmPub_"+h.prefix, "public")
	resp, raw = h.doJSON(http.MethodPost, "/api/abuse-reports", sharedUserTok, map[string]any{
		"project_id": adminProjID,
		"reason":     "other",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create report on admin project failed: %d %s", resp.StatusCode, string(raw))
	}
	var admRep struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &admRep)

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", admRep.ID), modTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"author_banned"},
	})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "cannot ban a system administrator") {
		t.Fatalf("expected 400 preventing ban of system admin, got %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", admRep.ID), adminTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"author_banned"},
	})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "cannot ban yourself") {
		t.Fatalf("expected 400 preventing self-ban, got %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/abuse-reports", ownerTok, map[string]any{
		"project_id": privProjID,
		"reason":     "inappropriate",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create private project report failed: %d %s", resp.StatusCode, string(raw))
	}
	var privProjRep struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &privProjRep)

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", privProjRep.ID), modTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"content_restored"},
	})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "content_restored can only be applied to files") {
		t.Fatalf("expected 400 preventing content_restored on private project, got %d %s", resp.StatusCode, string(raw))
	}

	var privType, repStatus string
	if err := h.pool.QueryRow(ctx, `SELECT project_type::text FROM project WHERE id = $1`, privProjID).Scan(&privType); err != nil {
		t.Fatalf("query private project type: %v", err)
	}
	if privType != "private" {
		t.Fatalf("private project became %q after rejected content_restored", privType)
	}
	if err := h.pool.QueryRow(ctx, `SELECT status::text FROM abuse_report WHERE id = $1`, privProjRep.ID).Scan(&repStatus); err != nil {
		t.Fatalf("query report status: %v", err)
	}
	if repStatus != "pending" {
		t.Fatalf("expected rejected report to stay pending, got %q", repStatus)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", admRep.ID), modTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"content_removed"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("hide public project via content_removed failed: %d %s", resp.StatusCode, string(raw))
	}
	var hiddenType string
	if err := h.pool.QueryRow(ctx, `SELECT project_type::text FROM project WHERE id = $1`, adminProjID).Scan(&hiddenType); err != nil {
		t.Fatalf("query hidden project type: %v", err)
	}
	if hiddenType != "private" {
		t.Fatalf("expected public project to become private after content_removed, got %q", hiddenType)
	}

	resp, raw = h.doJSON(http.MethodPost, "/api/abuse-reports", adminTok, map[string]any{
		"project_id": adminProjID,
		"reason":     "other",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create follow-up project report failed: %d %s", resp.StatusCode, string(raw))
	}
	var hiddenRep struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &hiddenRep)
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", hiddenRep.ID), modTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"content_restored"},
	})
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(string(raw), "content_restored can only be applied to files") {
		t.Fatalf("expected 400 preventing content_restored on hidden project, got %d %s", resp.StatusCode, string(raw))
	}
	if err := h.pool.QueryRow(ctx, `SELECT project_type::text FROM project WHERE id = $1`, adminProjID).Scan(&hiddenType); err != nil {
		t.Fatalf("re-query hidden project type: %v", err)
	}
	if hiddenType != "private" {
		t.Fatalf("hidden project must remain private, got %q", hiddenType)
	}

	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/nodes/%d/trash", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("trash file failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/moderation/reports/%d/resolve", fileRep.ID), modTok, map[string]any{
		"decision":           "action_taken",
		"resolution_actions": []string{"content_restored"},
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expected content_restored to succeed on trashed file, got %d %s", resp.StatusCode, string(raw))
	}
	var trashedAt *time.Time
	if err := h.pool.QueryRow(ctx, `SELECT trashed_at FROM file_node WHERE id = $1`, fileID).Scan(&trashedAt); err != nil {
		t.Fatalf("query file trashed_at: %v", err)
	}
	if trashedAt != nil {
		t.Fatalf("expected file to be restored from trash, got trashed_at=%v", *trashedAt)
	}
}

func TestAPIIntegration_RemainingEndpointsCompleteCoverage(t *testing.T) {
	h := newAPITestHarness(t)
	ctx := context.Background()

	resp, raw := h.doJSON(http.MethodGet, "/healthz", "", nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"ok"`) {
		t.Fatalf("GET /healthz failed: %d %s", resp.StatusCode, string(raw))
	}

	ownerID, ownerName, ownerTok := h.registerUser("eown", "password123")
	user2ID, user2Name, user2Tok := h.registerUser("eu2", "password123")
	adminID, adminName, _ := h.registerUser("eadm", "password123")

	if _, err := h.pool.Exec(ctx, `UPDATE app_user SET system_role = 'admin' WHERE id = $1`, adminID); err != nil {
		t.Fatalf("promote admin: %v", err)
	}
	resp, raw = h.doJSON(http.MethodPost, "/_admin/api/login", "", map[string]any{
		"username": adminName,
		"password": "password123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("admin login failed: %d %s", resp.StatusCode, string(raw))
	}
	var admLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &admLogin)
	adminTok := admLogin.Token

	resp, raw = h.doJSON(http.MethodGet, "/api/me/settings", ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"theme"`) {
		t.Fatalf("GET /api/me/settings failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPost, "/api/auth/login", "", map[string]any{
		"username": ownerName,
		"password": "password123",
	})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("second login failed: %d %s", resp.StatusCode, string(raw))
	}
	var secondLogin struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(raw, &secondLogin)
	resp, raw = h.doJSON(http.MethodGet, "/api/me/sessions", ownerTok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("GET /api/me/sessions failed: %d %s", resp.StatusCode, string(raw))
	}
	var sessions []struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &sessions)
	if len(sessions) < 2 {
		t.Fatalf("expected >=2 sessions, got %d", len(sessions))
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/me/sessions/%d", sessions[len(sessions)-1].ID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /api/me/sessions/{id} failed: %d", resp.StatusCode)
	}

	projID := h.createProject(ownerTok, "Full_"+h.prefix, "private")
	wsURL := "ws" + strings.TrimPrefix(h.server.URL, "http") + "/api/ws"
	wsConn, _, wsErr := websocket.DefaultDialer.Dial(wsURL, http.Header{"Authorization": []string{"Bearer " + ownerTok}})
	if wsErr != nil {
		t.Fatalf("dial /api/ws failed: %v", wsErr)
	}
	defer func() { _ = wsConn.Close() }()

	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/projects/%d", projID), ownerTok, map[string]any{
		"name":               "FullRenamed_" + h.prefix,
		"update_description": true,
		"description":        "Updated description",
		"project_type":       "public",
	})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "FullRenamed_") {
		t.Fatalf("PATCH /api/projects/{id} failed: %d %s", resp.StatusCode, string(raw))
	}
	_ = wsConn.SetReadDeadline(time.Now().Add(2 * time.Second))
	var wsEv appactivity.RealtimeEvent
	if err := wsConn.ReadJSON(&wsEv); err != nil || wsEv.ProjectID == nil || *wsEv.ProjectID != projID {
		t.Fatalf("expected WS event for project %d, got %+v err=%v", projID, wsEv, err)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/invitations", projID), ownerTok, map[string]any{
		"invitee_id": user2ID,
		"role":       "viewer",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create inv1 failed: %d %s", resp.StatusCode, string(raw))
	}
	var inv1 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv1)
	resp, raw = h.doJSON(http.MethodGet, "/api/invitations", user2Tok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"id":%d`, inv1.ID)) {
		t.Fatalf("GET /api/invitations failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d/invitations", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"id":%d`, inv1.ID)) {
		t.Fatalf("GET /api/projects/{id}/invitations failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/invitations/%d/decline", inv1.ID), user2Tok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"declined"`) {
		t.Fatalf("POST /api/invitations/{id}/decline failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/invitations", projID), ownerTok, map[string]any{
		"invitee_id": user2ID,
		"role":       "viewer",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create inv2 failed: %d %s", resp.StatusCode, string(raw))
	}
	var inv2 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv2)
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/invitations/%d/revoke", inv2.ID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"revoked"`) {
		t.Fatalf("POST /api/invitations/{id}/revoke failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/invitations", projID), ownerTok, map[string]any{
		"invitee_id": user2ID,
		"role":       "viewer",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create inv3 failed: %d %s", resp.StatusCode, string(raw))
	}
	var inv3 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &inv3)
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/invitations/%d/accept", inv3.ID), user2Tok, nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("accept inv3 failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d/members", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), user2Name) {
		t.Fatalf("GET /api/projects/{id}/members failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPatch, fmt.Sprintf("/api/projects/%d/members/%d", projID, user2ID), ownerTok, map[string]any{"role_type": "redactor"})
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"redactor"`) {
		t.Fatalf("PATCH /api/projects/{id}/members/{uid} failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/projects/%d/members/%d", projID, user2ID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /api/projects/{id}/members/{uid} failed: %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/uploads", projID), ownerTok, map[string]any{
		"file_name": "cancel-me.txt",
		"size":      100,
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("init cancel upload failed: %d %s", resp.StatusCode, string(raw))
	}
	var cancelTicket struct {
		TicketID int64 `json:"ticket_id"`
	}
	_ = json.Unmarshal(raw, &cancelTicket)
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/uploads/%d/cancel", cancelTicket.TicketID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("POST /api/uploads/{id}/cancel failed: %d", resp.StatusCode)
	}

	fileID, snapID := h.uploadFile(ownerTok, projID, nil, nil, "temp-doc.txt", 128, "text/plain")
	resp, _ = h.doJSON(http.MethodPut, fmt.Sprintf("/api/nodes/%d/roles/%d", fileID, user2ID), ownerTok, map[string]any{"role_type": "comment"})
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("PUT node role failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/nodes/%d/roles", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), user2Name) {
		t.Fatalf("GET /api/nodes/{id}/roles failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, _ = h.doJSON(http.MethodPost, fmt.Sprintf("/api/snapshots/%d/comments", snapID), user2Tok, map[string]any{"content": "Snap note"})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create snapshot comment failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/snapshots/%d/comments", snapID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), "Snap note") {
		t.Fatalf("GET /api/snapshots/{id}/comments failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d/activity", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || len(raw) < 5 {
		t.Fatalf("GET /api/projects/{id}/activity failed: %d %s", resp.StatusCode, string(raw))
	}

	var jobID int64
	if err := h.pool.QueryRow(ctx, `SELECT id FROM processing_job WHERE snapshot_id = $1 ORDER BY id DESC LIMIT 1`, snapID).Scan(&jobID); err != nil {
		t.Fatalf("query job: %v", err)
	}
	if _, err := h.pool.Exec(ctx, `UPDATE processing_job SET status = 'acquired', acquired_at = now(), lease_expires_at = now() + interval '5 minutes' WHERE id = $1`, jobID); err != nil {
		t.Fatalf("acquire job: %v", err)
	}
	if _, err := h.workerSvc.PublishResult(ctx, appindexing.PublishResultInput{
		JobID:        jobID,
		Success:      false,
		ErrorMessage: "simulated processor failure",
	}); err != nil {
		t.Fatalf("fail job: %v", err)
	}
	if _, err := h.pool.Exec(ctx, `UPDATE processing_job SET status = 'failed' WHERE id = $1`, jobID); err != nil {
		t.Fatalf("set job failed: %v", err)
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/_admin/api/jobs/%d/retry", jobID), adminTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"pending"`) {
		t.Fatalf("POST /_admin/api/jobs/{id}/retry failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/nodes/%d", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /api/nodes/{id} failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodGet, fmt.Sprintf("/api/nodes/%d", fileID), ownerTok, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after permanent delete, got %d", resp.StatusCode)
	}

	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/ownership-transfers", projID), ownerTok, map[string]any{"to_user_id": user2ID})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create transfer 1 failed: %d %s", resp.StatusCode, string(raw))
	}
	var tr1 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &tr1)
	resp, raw = h.doJSON(http.MethodGet, "/api/ownership-transfers", user2Tok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"id":%d`, tr1.ID)) {
		t.Fatalf("GET /api/ownership-transfers failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/ownership-transfers/%d/decline", tr1.ID), user2Tok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"declined"`) {
		t.Fatalf("POST /api/ownership-transfers/{id}/decline failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/projects/%d/ownership-transfers", projID), ownerTok, map[string]any{"to_user_id": user2ID})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create transfer 2 failed: %d %s", resp.StatusCode, string(raw))
	}
	var tr2 struct {
		ID int64 `json:"id"`
	}
	_ = json.Unmarshal(raw, &tr2)
	resp, raw = h.doJSON(http.MethodPost, fmt.Sprintf("/api/ownership-transfers/%d/revoke", tr2.ID), ownerTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), `"revoked"`) {
		t.Fatalf("POST /api/ownership-transfers/{id}/revoke failed: %d %s", resp.StatusCode, string(raw))
	}

	resp, _ = h.doJSON(http.MethodPost, "/api/abuse-reports", user2Tok, map[string]any{
		"project_id": projID,
		"reason":     "spam",
	})
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("create project abuse report failed: %d", resp.StatusCode)
	}
	resp, raw = h.doJSON(http.MethodGet, "/api/moderation/reports?status=pending&reason=spam", adminTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"project_id":%d`, projID)) {
		t.Fatalf("GET /api/moderation/reports?reason=spam failed: %d %s", resp.StatusCode, string(raw))
	}
	resp, raw = h.doJSON(http.MethodGet, "/_admin/api/users?search="+ownerName, adminTok, nil)
	if resp.StatusCode != http.StatusOK || !strings.Contains(string(raw), fmt.Sprintf(`"id":%d`, ownerID)) {
		t.Fatalf("GET /_admin/api/users failed: %d %s", resp.StatusCode, string(raw))
	}

	_, _ = h.uploadFile(ownerTok, projID, nil, nil, "cascade-delete.txt", 64, "text/plain")
	resp, _ = h.doJSON(http.MethodDelete, fmt.Sprintf("/api/projects/%d", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("DELETE /api/projects/{id} failed: %d", resp.StatusCode)
	}
	resp, _ = h.doJSON(http.MethodGet, fmt.Sprintf("/api/projects/%d", projID), ownerTok, nil)
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 after DELETE project, got %d", resp.StatusCode)
	}
}

func TestAPIIntegration_Verify100PercentRouteCoverage(t *testing.T) {
	if strings.TrimSpace(os.Getenv("DATABASE_URL")) == "" {
		t.Skip("DATABASE_URL not set; skipping route coverage verification")
	}

	integrationRouteMu.Lock()
	scenarios := integrationScenariosRun
	all := make([]string, 0, len(integrationAllRoutes))
	for r := range integrationAllRoutes {
		all = append(all, r)
	}
	hits := make(map[string]int, len(integrationRoutesHit))
	for k, v := range integrationRoutesHit {
		hits[k] = v
	}
	integrationRouteMu.Unlock()

	if scenarios < 9 {
		t.Skipf("partial run (%d/9 integration scenarios); skipping 100%% route coverage check", scenarios)
	}

	sort.Strings(all)
	var uncovered []string
	for _, route := range all {
		if hits[route] == 0 {
			uncovered = append(uncovered, route)
		}
	}
	if len(uncovered) > 0 {
		t.Fatalf("uncovered backend HTTP routes (%d/%d):\n  %s", len(uncovered), len(all), strings.Join(uncovered, "\n  "))
	}
	t.Logf("100%% HTTP API route coverage verified: %d/%d registered routes executed against PostgreSQL with zero 500s", len(all), len(all))
}
