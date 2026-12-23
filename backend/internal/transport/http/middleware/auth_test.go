package middleware

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type stubAuthenticator struct {
	actors map[string]shared.Actor
	errs   map[string]error
}

func (s *stubAuthenticator) AuthenticateSession(_ context.Context, rawToken string) (shared.Actor, error) {
	if err, ok := s.errs[rawToken]; ok {
		return shared.Actor{}, err
	}
	if actor, ok := s.actors[rawToken]; ok {
		return actor, nil
	}
	return shared.Actor{}, shared.ErrUnauthorized
}

func TestOptionalAuth(t *testing.T) {
	auth := &stubAuthenticator{
		actors: map[string]shared.Actor{
			"valid-cookie": {UserID: 7, Username: "alice", SystemRole: shared.SystemRoleUser, Authenticated: true},
		},
		errs: map[string]error{
			"disabled-token": shared.ErrUserDisabled,
		},
	}

	var seenActor shared.Actor
	handler := OptionalAuth(auth)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seenActor = shared.ActorFromContext(r.Context())
		w.WriteHeader(http.StatusOK)
	}))

	reqGuest := httptest.NewRequest(http.MethodGet, "/api/projects?scope=public", nil)
	recGuest := httptest.NewRecorder()
	handler.ServeHTTP(recGuest, reqGuest)
	if recGuest.Code != http.StatusOK || seenActor.Authenticated {
		t.Fatalf("expected guest pass-through, code=%d actor=%+v", recGuest.Code, seenActor)
	}

	reqCookie := httptest.NewRequest(http.MethodGet, "/api/projects?scope=public", nil)
	reqCookie.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "valid-cookie"})
	recCookie := httptest.NewRecorder()
	handler.ServeHTTP(recCookie, reqCookie)
	if recCookie.Code != http.StatusOK || !seenActor.Authenticated || seenActor.UserID != 7 {
		t.Fatalf("expected authenticated actor 7 from cookie, code=%d actor=%+v", recCookie.Code, seenActor)
	}

	reqStale := httptest.NewRequest(http.MethodGet, "/api/projects?scope=public", nil)
	reqStale.AddCookie(&http.Cookie{Name: SessionCookieName, Value: "expired-cookie"})
	recStale := httptest.NewRecorder()
	handler.ServeHTTP(recStale, reqStale)
	if recStale.Code != http.StatusOK || seenActor.Authenticated {
		t.Fatalf("expected stale cookie to degrade to guest on OptionalAuth, code=%d actor=%+v", recStale.Code, seenActor)
	}

	reqDisabled := httptest.NewRequest(http.MethodGet, "/api/projects?scope=public", nil)
	reqDisabled.Header.Set("Authorization", "Bearer disabled-token")
	recDisabled := httptest.NewRecorder()
	handler.ServeHTTP(recDisabled, reqDisabled)
	if recDisabled.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for disabled user, got %d", recDisabled.Code)
	}
}

func TestRequireAuthAndRequireSystemRole(t *testing.T) {
	auth := &stubAuthenticator{
		actors: map[string]shared.Actor{
			"user-tok":  {UserID: 1, Username: "u1", SystemRole: shared.SystemRoleUser, Authenticated: true},
			"admin-tok": {UserID: 2, Username: "admin", SystemRole: shared.SystemRoleAdmin, Authenticated: true},
		},
	}

	protected := RequireAuth(auth)(RequireSystemRole(shared.SystemRoleAdmin)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})))

	recNoAuth := httptest.NewRecorder()
	protected.ServeHTTP(recNoAuth, httptest.NewRequest(http.MethodGet, "/_admin/api/users", nil))
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", recNoAuth.Code)
	}
	var errBody authErrorBody
	if err := json.Unmarshal(recNoAuth.Body.Bytes(), &errBody); err != nil || errBody.Error.Code != "UNAUTHORIZED" {
		t.Fatalf("expected UNAUTHORIZED json body, got %s", recNoAuth.Body.String())
	}

	reqUser := httptest.NewRequest(http.MethodGet, "/_admin/api/users", nil)
	reqUser.Header.Set("Authorization", "Bearer user-tok")
	recUser := httptest.NewRecorder()
	protected.ServeHTTP(recUser, reqUser)
	if recUser.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin user, got %d", recUser.Code)
	}

	reqAdmin := httptest.NewRequest(http.MethodGet, "/_admin/api/users", nil)
	reqAdmin.Header.Set("Authorization", "Bearer admin-tok")
	recAdmin := httptest.NewRecorder()
	protected.ServeHTTP(recAdmin, reqAdmin)
	if recAdmin.Code != http.StatusOK {
		t.Fatalf("expected 200 for admin, got %d", recAdmin.Code)
	}
}
