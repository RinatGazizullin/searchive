package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	appidentity "github.com/RinatGazizullin/searchive/backend/internal/application/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type stubUsersService struct {
	now          time.Time
	lastFilter   identity.ListUsersFilter
	passwordDone bool
	revokedID    int64
}

func (s *stubUsersService) GetMe(_ context.Context, actor shared.Actor) (identity.User, error) {
	return identity.User{
		ID:                  actor.UserID,
		Username:            actor.Username,
		CreatedAt:           s.now,
		SystemRole:          actor.SystemRole,
		NotificationsReadAt: s.now,
	}, nil
}

func (s *stubUsersService) UpdateProfile(_ context.Context, actor shared.Actor, cmd appidentity.UpdateProfileCommand) (identity.User, error) {
	return identity.User{
		ID:                  actor.UserID,
		Username:            actor.Username,
		CreatedAt:           s.now,
		FirstName:           cmd.FirstName,
		SecondName:          cmd.SecondName,
		SystemRole:          actor.SystemRole,
		NotificationsReadAt: s.now,
	}, nil
}

func (s *stubUsersService) ChangePassword(_ context.Context, _ shared.Actor, _ appidentity.ChangePasswordCommand) error {
	s.passwordDone = true
	return nil
}

func (s *stubUsersService) GetSettings(_ context.Context, _ shared.Actor) (identity.Settings, error) {
	return identity.Settings{ID: 1, Theme: identity.ThemeDark, Palette: identity.PaletteSapphire, CreatedAt: s.now}, nil
}

func (s *stubUsersService) UpdateSettings(_ context.Context, _ shared.Actor, cmd appidentity.UpdateSettingsCommand) (identity.Settings, error) {
	theme := identity.ThemeDark
	if cmd.Theme != nil {
		theme = *cmd.Theme
	}
	palette := identity.PaletteSapphire
	if cmd.Palette != nil {
		palette = *cmd.Palette
	}
	return identity.Settings{ID: 1, Theme: theme, Palette: palette, CreatedAt: s.now}, nil
}

func (s *stubUsersService) ListSessions(_ context.Context, actor shared.Actor) ([]identity.Session, error) {
	return []identity.Session{{
		ID:         5,
		UserID:     actor.UserID,
		CreatedAt:  s.now,
		LastUsedAt: s.now,
		ExpiresAt:  s.now.Add(time.Hour),
	}}, nil
}

func (s *stubUsersService) RevokeSession(_ context.Context, _ shared.Actor, sessionID int64) error {
	s.revokedID = sessionID
	return nil
}

func (s *stubUsersService) MarkNotificationsRead(_ context.Context, _ shared.Actor, readAt *time.Time) (time.Time, error) {
	if readAt != nil {
		return *readAt, nil
	}
	return s.now, nil
}

func (s *stubUsersService) SearchUsers(_ context.Context, _ shared.Actor, _ string, _ int32) ([]identity.User, error) {
	return []identity.User{{
		ID:                  2,
		Username:            "bob",
		CreatedAt:           s.now,
		SystemRole:          shared.SystemRoleUser,
		NotificationsReadAt: s.now,
	}}, nil
}

func (s *stubUsersService) AdminListUsers(_ context.Context, _ shared.Actor, filter identity.ListUsersFilter) ([]identity.User, error) {
	s.lastFilter = filter
	return []identity.User{{
		ID:                  2,
		Username:            "bob",
		CreatedAt:           s.now,
		SystemRole:          shared.SystemRoleModerator,
		NotificationsReadAt: s.now,
	}}, nil
}

func (s *stubUsersService) AdminUpdateUserRole(_ context.Context, _ shared.Actor, targetUserID int64, role shared.SystemRole) (identity.User, error) {
	return identity.User{
		ID:                  targetUserID,
		Username:            "bob",
		CreatedAt:           s.now,
		SystemRole:          role,
		NotificationsReadAt: s.now,
	}, nil
}

func (s *stubUsersService) AdminSetUserDisabled(_ context.Context, _ shared.Actor, targetUserID int64, disabled bool) (identity.User, error) {
	return identity.User{
		ID:                  targetUserID,
		Username:            "bob",
		CreatedAt:           s.now,
		SystemRole:          shared.SystemRoleUser,
		IsDisabled:          disabled,
		NotificationsReadAt: s.now,
	}, nil
}

type mapSessionAuth map[string]shared.Actor

func (m mapSessionAuth) AuthenticateSession(_ context.Context, token string) (shared.Actor, error) {
	if a, ok := m[token]; ok {
		return a, nil
	}
	return shared.Actor{}, shared.ErrUnauthorized
}

func TestUsersHandlerMeAndAdminRoutes(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	svc := &stubUsersService{now: now}

	auth := mapSessionAuth{
		"user-tok":  {UserID: 1, Username: "alice", SystemRole: shared.SystemRoleUser, Authenticated: true},
		"admin-tok": {UserID: 9, Username: "root", SystemRole: shared.SystemRoleAdmin, Authenticated: true},
	}

	r := chi.NewRouter()
	NewUsersHandler(svc, false).RegisterRoutes(
		r,
		middleware.RequireAuth(auth),
		middleware.RequireSystemRole(shared.SystemRoleAdmin),
	)

	reqMe := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	reqMe.Header.Set("Authorization", "Bearer user-tok")
	recMe := httptest.NewRecorder()
	r.ServeHTTP(recMe, reqMe)
	if recMe.Code != http.StatusOK {
		t.Fatalf("expected 200 /api/me, got %d", recMe.Code)
	}

	reqPwd := httptest.NewRequest(http.MethodPost, "/api/me/password", bytes.NewBufferString(`{"current_password":"old","new_password":"newpassword123"}`))
	reqPwd.Header.Set("Authorization", "Bearer user-tok")
	recPwd := httptest.NewRecorder()
	r.ServeHTTP(recPwd, reqPwd)
	if recPwd.Code != http.StatusNoContent || !svc.passwordDone {
		t.Fatalf("expected 204 change password, got %d", recPwd.Code)
	}

	reqRead := httptest.NewRequest(http.MethodPost, "/api/me/notifications/read", nil)
	reqRead.Header.Set("Authorization", "Bearer user-tok")
	recRead := httptest.NewRecorder()
	r.ServeHTTP(recRead, reqRead)
	if recRead.Code != http.StatusOK {
		t.Fatalf("expected 200 mark notifications read with empty body, got %d body=%s", recRead.Code, recRead.Body.String())
	}

	reqRevoke := httptest.NewRequest(http.MethodDelete, "/api/me/sessions/5", nil)
	reqRevoke.Header.Set("Authorization", "Bearer user-tok")
	recRevoke := httptest.NewRecorder()
	r.ServeHTTP(recRevoke, reqRevoke)
	if recRevoke.Code != http.StatusNoContent || svc.revokedID != 5 {
		t.Fatalf("expected 204 revoke session 5, got %d id=%d", recRevoke.Code, svc.revokedID)
	}

	reqSearch := httptest.NewRequest(http.MethodGet, "/api/users/search?q=bo", nil)
	reqSearch.Header.Set("Authorization", "Bearer user-tok")
	recSearch := httptest.NewRecorder()
	r.ServeHTTP(recSearch, reqSearch)
	if recSearch.Code != http.StatusOK {
		t.Fatalf("expected 200 user search, got %d", recSearch.Code)
	}

	reqNonAdmin := httptest.NewRequest(http.MethodGet, "/_admin/api/users", nil)
	reqNonAdmin.Header.Set("Authorization", "Bearer user-tok")
	recNonAdmin := httptest.NewRecorder()
	r.ServeHTTP(recNonAdmin, reqNonAdmin)
	if recNonAdmin.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin user list, got %d", recNonAdmin.Code)
	}

	reqAdminList := httptest.NewRequest(http.MethodGet, "/_admin/api/users?system_role=moderator&is_disabled=false&search=bo", nil)
	reqAdminList.Header.Set("Authorization", "Bearer admin-tok")
	recAdminList := httptest.NewRecorder()
	r.ServeHTTP(recAdminList, reqAdminList)
	if recAdminList.Code != http.StatusOK {
		t.Fatalf("expected 200 admin user list, got %d", recAdminList.Code)
	}
	if svc.lastFilter.SystemRole == nil || *svc.lastFilter.SystemRole != shared.SystemRoleModerator {
		t.Fatalf("expected moderator filter, got %+v", svc.lastFilter)
	}

	reqMissingDisabled := httptest.NewRequest(http.MethodPatch, "/_admin/api/users/2/disabled", bytes.NewBufferString(`{}`))
	reqMissingDisabled.Header.Set("Authorization", "Bearer admin-tok")
	recMissingDisabled := httptest.NewRecorder()
	r.ServeHTTP(recMissingDisabled, reqMissingDisabled)
	if recMissingDisabled.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when is_disabled omitted, got %d", recMissingDisabled.Code)
	}

	reqDisable := httptest.NewRequest(http.MethodPatch, "/_admin/api/users/2/disabled", bytes.NewBufferString(`{"is_disabled":true}`))
	reqDisable.Header.Set("Authorization", "Bearer admin-tok")
	recDisable := httptest.NewRecorder()
	r.ServeHTTP(recDisable, reqDisable)
	if recDisable.Code != http.StatusOK {
		t.Fatalf("expected 200 disable user, got %d", recDisable.Code)
	}
	var updated userDTO
	if err := json.Unmarshal(recDisable.Body.Bytes(), &updated); err != nil || !updated.IsDisabled {
		t.Fatalf("expected is_disabled=true, got %s", recDisable.Body.String())
	}
}
