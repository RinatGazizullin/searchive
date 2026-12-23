package middleware

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const SessionCookieName = "searchive_session"

type SessionAuthenticator interface {
	AuthenticateSession(ctx context.Context, rawToken string) (shared.Actor, error)
}

type authErrorBody struct {
	Error authErrorDetail `json:"error"`
}

type authErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func ExtractSessionToken(r *http.Request) string {
	if authHeader := strings.TrimSpace(r.Header.Get("Authorization")); authHeader != "" {
		if len(authHeader) >= 7 && strings.EqualFold(authHeader[:7], "Bearer ") {
			if token := strings.TrimSpace(authHeader[7:]); token != "" {
				return token
			}
		}
	}
	if cookie, err := r.Cookie(SessionCookieName); err == nil {
		if token := strings.TrimSpace(cookie.Value); token != "" {
			return token
		}
	}
	return ""
}

func OptionalAuth(auth SessionAuthenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := ExtractSessionToken(r)
			if token == "" {
				next.ServeHTTP(w, r)
				return
			}
			actor, err := auth.AuthenticateSession(r.Context(), token)
			if err != nil {
				if errors.Is(err, shared.ErrUserDisabled) {
					writeAuthError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
					return
				}
				if errors.Is(err, shared.ErrUnauthorized) {
					next.ServeHTTP(w, r)
					return
				}
				writeAuthError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
				return
			}
			next.ServeHTTP(w, r.WithContext(shared.WithActor(r.Context(), actor)))
		})
	}
}

func RequireAuth(auth SessionAuthenticator) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if existing := shared.ActorFromContext(r.Context()); existing.Authenticated {
				next.ServeHTTP(w, r)
				return
			}
			token := ExtractSessionToken(r)
			if token == "" {
				writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", shared.ErrUnauthorized.Error())
				return
			}
			actor, err := auth.AuthenticateSession(r.Context(), token)
			if err != nil {
				switch {
				case errors.Is(err, shared.ErrUnauthorized):
					writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", err.Error())
				case errors.Is(err, shared.ErrUserDisabled), errors.Is(err, shared.ErrForbidden):
					writeAuthError(w, http.StatusForbidden, "FORBIDDEN", err.Error())
				default:
					writeAuthError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "internal server error")
				}
				return
			}
			next.ServeHTTP(w, r.WithContext(shared.WithActor(r.Context(), actor)))
		})
	}
}

func RequireSystemRole(allowed ...shared.SystemRole) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			actor := shared.ActorFromContext(r.Context())
			if !actor.Authenticated {
				writeAuthError(w, http.StatusUnauthorized, "UNAUTHORIZED", shared.ErrUnauthorized.Error())
				return
			}
			for _, role := range allowed {
				if actor.SystemRole == role {
					next.ServeHTTP(w, r)
					return
				}
			}
			writeAuthError(w, http.StatusForbidden, "FORBIDDEN", shared.ErrForbidden.Error())
		})
	}
}

func writeAuthError(w http.ResponseWriter, status int, code, message string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(authErrorBody{
		Error: authErrorDetail{
			Code:    code,
			Message: message,
		},
	})
}
