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

type stubAuthService struct {
	registerFn   func(ctx context.Context, cmd appidentity.RegisterCommand) (appidentity.AuthResult, error)
	loginFn      func(ctx context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error)
	adminLoginFn func(ctx context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error)
	logoutFn     func(ctx context.Context, actor shared.Actor, rawToken string) error
}

var (
	_ AuthService                     = (*appidentity.Service)(nil)
	_ UsersService                    = (*appidentity.Service)(nil)
	_ QuotaService                    = (*appidentity.Service)(nil)
	_ middleware.SessionAuthenticator = (*appidentity.Service)(nil)
)

func (s *stubAuthService) Register(ctx context.Context, cmd appidentity.RegisterCommand) (appidentity.AuthResult, error) {
	return s.registerFn(ctx, cmd)
}

func (s *stubAuthService) Login(ctx context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error) {
	return s.loginFn(ctx, cmd)
}

func (s *stubAuthService) AdminLogin(ctx context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error) {
	return s.adminLoginFn(ctx, cmd)
}

func (s *stubAuthService) Logout(ctx context.Context, actor shared.Actor, rawToken string) error {
	return s.logoutFn(ctx, actor, rawToken)
}

type staticSessionAuth struct {
	actor shared.Actor
}

func (a staticSessionAuth) AuthenticateSession(_ context.Context, token string) (shared.Actor, error) {
	if token == "good-token" {
		return a.actor, nil
	}
	return shared.Actor{}, shared.ErrUnauthorized
}

func TestAuthHandlerRegisterLoginLogoutAndAdminLogin(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	exp := now.Add(24 * time.Hour)
	var loggedOutToken string

	svc := &stubAuthService{
		registerFn: func(_ context.Context, cmd appidentity.RegisterCommand) (appidentity.AuthResult, error) {
			return appidentity.AuthResult{
				User: identity.User{
					ID:                  1,
					Username:            cmd.Username,
					CreatedAt:           now,
					SystemRole:          shared.SystemRoleUser,
					NotificationsReadAt: now,
				},
				Token:     "good-token",
				ExpiresAt: exp,
			}, nil
		},
		loginFn: func(_ context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error) {
			if cmd.Password != "secret123" {
				return appidentity.AuthResult{}, shared.ErrUnauthorized
			}
			return appidentity.AuthResult{
				User: identity.User{
					ID:                  1,
					Username:            cmd.Username,
					CreatedAt:           now,
					SystemRole:          shared.SystemRoleUser,
					NotificationsReadAt: now,
				},
				Token:     "good-token",
				ExpiresAt: exp,
			}, nil
		},
		adminLoginFn: func(_ context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error) {
			if cmd.Username != "admin" {
				return appidentity.AuthResult{}, shared.ErrForbidden
			}
			return appidentity.AuthResult{
				User: identity.User{
					ID:                  99,
					Username:            "admin",
					CreatedAt:           now,
					SystemRole:          shared.SystemRoleAdmin,
					NotificationsReadAt: now,
				},
				Token:     "admin-token",
				ExpiresAt: exp,
			}, nil
		},
		logoutFn: func(_ context.Context, _ shared.Actor, rawToken string) error {
			loggedOutToken = rawToken
			return nil
		},
	}

	r := chi.NewRouter()
	authMW := middleware.RequireAuth(staticSessionAuth{
		actor: shared.Actor{UserID: 1, Username: "alice", SystemRole: shared.SystemRoleUser, SessionID: 10, Authenticated: true},
	})
	NewAuthHandler(svc, false).RegisterRoutes(r, authMW)

	regReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"username":"alice","password":"secret123"}`))
	regRec := httptest.NewRecorder()
	r.ServeHTTP(regRec, regReq)
	if regRec.Code != http.StatusCreated {
		t.Fatalf("expected 201 register, got %d body=%s", regRec.Code, regRec.Body.String())
	}
	cookies := regRec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].Name != middleware.SessionCookieName || !cookies[0].HttpOnly || cookies[0].SameSite != http.SameSiteLaxMode {
		t.Fatalf("expected HttpOnly SameSite=Lax searchive_session cookie, got %+v", cookies)
	}

	var authResp authResponseDTO
	if err := json.Unmarshal(regRec.Body.Bytes(), &authResp); err != nil || authResp.Token != "good-token" {
		t.Fatalf("unexpected auth response: %s", regRec.Body.String())
	}

	badLogin := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"username":"alice","password":"wrong"}`))
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badLogin)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on wrong password, got %d", badRec.Code)
	}

	nonAdmin := httptest.NewRequest(http.MethodPost, "/_admin/api/login", bytes.NewBufferString(`{"username":"alice","password":"secret123"}`))
	nonAdminRec := httptest.NewRecorder()
	r.ServeHTTP(nonAdminRec, nonAdmin)
	if nonAdminRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 on non-admin login, got %d", nonAdminRec.Code)
	}

	logoutReq := httptest.NewRequest(http.MethodPost, "/api/auth/logout", nil)
	logoutReq.Header.Set("Authorization", "Bearer good-token")
	logoutRec := httptest.NewRecorder()
	r.ServeHTTP(logoutRec, logoutReq)
	if logoutRec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on logout, got %d", logoutRec.Code)
	}
	if loggedOutToken != "good-token" {
		t.Fatalf("expected logout token good-token, got %q", loggedOutToken)
	}
	cleared := logoutRec.Result().Cookies()
	if len(cleared) != 1 || cleared[0].MaxAge != -1 {
		t.Fatalf("expected cleared session cookie, got %+v", cleared)
	}
}
