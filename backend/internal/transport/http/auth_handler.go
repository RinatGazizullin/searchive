package http

import (
	"context"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	appidentity "github.com/RinatGazizullin/searchive/backend/internal/application/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type AuthService interface {
	Register(ctx context.Context, cmd appidentity.RegisterCommand) (appidentity.AuthResult, error)
	Login(ctx context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error)
	AdminLogin(ctx context.Context, cmd appidentity.LoginCommand) (appidentity.AuthResult, error)
	Logout(ctx context.Context, actor shared.Actor, rawToken string) error
}

type AuthHandler struct {
	svc          AuthService
	cookieSecure bool
}

func NewAuthHandler(svc AuthService, cookieSecure bool) *AuthHandler {
	return &AuthHandler{
		svc:          svc,
		cookieSecure: cookieSecure,
	}
}

func (h *AuthHandler) RegisterRoutes(r chi.Router, requireAuth func(http.Handler) http.Handler) {
	r.Post("/api/auth/register", h.Register)
	r.Post("/api/auth/login", h.Login)
	r.With(requireAuth).Post("/api/auth/logout", h.Logout)
	r.Post("/_admin/api/login", h.AdminLogin)
}

type registerRequestDTO struct {
	Username   string  `json:"username"`
	Password   string  `json:"password"`
	FirstName  *string `json:"first_name"`
	SecondName *string `json:"second_name"`
}

type loginRequestDTO struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type authResponseDTO struct {
	User      userDTO `json:"user"`
	Token     string  `json:"token"`
	ExpiresAt string  `json:"expires_at"`
}

type userDTO struct {
	ID                  int64   `json:"id"`
	Username            string  `json:"username"`
	CreatedAt           string  `json:"created_at"`
	FirstName           *string `json:"first_name"`
	SecondName          *string `json:"second_name"`
	SystemRole          string  `json:"system_role"`
	IsDisabled          bool    `json:"is_disabled"`
	NotificationsReadAt string  `json:"notifications_read_at"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	res, err := h.svc.Register(r.Context(), appidentity.RegisterCommand{
		Username:   req.Username,
		Password:   req.Password,
		FirstName:  req.FirstName,
		SecondName: req.SecondName,
		UserAgent:  extractUserAgent(r),
		IPAddress:  extractClientIP(r),
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	setSessionCookie(w, res.Token, res.ExpiresAt, h.cookieSecure)
	WriteJSON(w, http.StatusCreated, mapAuthResponse(res))
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	res, err := h.svc.Login(r.Context(), appidentity.LoginCommand{
		Username:  req.Username,
		Password:  req.Password,
		UserAgent: extractUserAgent(r),
		IPAddress: extractClientIP(r),
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	setSessionCookie(w, res.Token, res.ExpiresAt, h.cookieSecure)
	WriteJSON(w, http.StatusOK, mapAuthResponse(res))
}

func (h *AuthHandler) AdminLogin(w http.ResponseWriter, r *http.Request) {
	var req loginRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	res, err := h.svc.AdminLogin(r.Context(), appidentity.LoginCommand{
		Username:  req.Username,
		Password:  req.Password,
		UserAgent: extractUserAgent(r),
		IPAddress: extractClientIP(r),
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	setSessionCookie(w, res.Token, res.ExpiresAt, h.cookieSecure)
	WriteJSON(w, http.StatusOK, mapAuthResponse(res))
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	token := middleware.ExtractSessionToken(r)
	if err := h.svc.Logout(r.Context(), actor, token); err != nil {
		WriteError(w, err)
		return
	}
	clearSessionCookie(w, h.cookieSecure)
	WriteNoContent(w)
}

func mapAuthResponse(res appidentity.AuthResult) authResponseDTO {
	return authResponseDTO{
		User:      mapUserDTO(res.User),
		Token:     res.Token,
		ExpiresAt: res.ExpiresAt.UTC().Format(time.RFC3339),
	}
}

func mapUserDTO(u identity.User) userDTO {
	return userDTO{
		ID:                  u.ID,
		Username:            u.Username,
		CreatedAt:           u.CreatedAt.UTC().Format(time.RFC3339),
		FirstName:           u.FirstName,
		SecondName:          u.SecondName,
		SystemRole:          string(u.SystemRole),
		IsDisabled:          u.IsDisabled,
		NotificationsReadAt: u.NotificationsReadAt.UTC().Format(time.RFC3339),
	}
}

func setSessionCookie(w http.ResponseWriter, token string, expiresAt time.Time, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    token,
		Path:     "/",
		Expires:  expiresAt.UTC(),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func clearSessionCookie(w http.ResponseWriter, secure bool) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.SessionCookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		Expires:  time.Unix(0, 0).UTC(),
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func extractUserAgent(r *http.Request) *string {
	ua := strings.TrimSpace(r.UserAgent())
	if ua == "" {
		return nil
	}
	return &ua
}

func extractClientIP(r *http.Request) *string {
	if xff := strings.TrimSpace(r.Header.Get("X-Forwarded-For")); xff != "" {
		first, _, _ := strings.Cut(xff, ",")
		first = strings.TrimSpace(first)
		if first != "" {
			return &first
		}
	}
	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		return &xri
	}
	remote := strings.TrimSpace(r.RemoteAddr)
	if remote == "" {
		return nil
	}
	if host, _, err := net.SplitHostPort(remote); err == nil && host != "" {
		return &host
	}
	return &remote
}
