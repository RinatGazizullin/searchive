package http

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	appidentity "github.com/RinatGazizullin/searchive/backend/internal/application/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type UsersService interface {
	GetMe(ctx context.Context, actor shared.Actor) (identity.User, error)
	UpdateProfile(ctx context.Context, actor shared.Actor, cmd appidentity.UpdateProfileCommand) (identity.User, error)
	ChangePassword(ctx context.Context, actor shared.Actor, cmd appidentity.ChangePasswordCommand) error
	GetSettings(ctx context.Context, actor shared.Actor) (identity.Settings, error)
	UpdateSettings(ctx context.Context, actor shared.Actor, cmd appidentity.UpdateSettingsCommand) (identity.Settings, error)
	ListSessions(ctx context.Context, actor shared.Actor) ([]identity.Session, error)
	RevokeSession(ctx context.Context, actor shared.Actor, sessionID int64) error
	MarkNotificationsRead(ctx context.Context, actor shared.Actor, readAt *time.Time) (time.Time, error)
	SearchUsers(ctx context.Context, actor shared.Actor, query string, limit int32) ([]identity.User, error)
	AdminListUsers(ctx context.Context, actor shared.Actor, filter identity.ListUsersFilter) ([]identity.User, error)
	AdminUpdateUserRole(ctx context.Context, actor shared.Actor, targetUserID int64, role shared.SystemRole) (identity.User, error)
	AdminSetUserDisabled(ctx context.Context, actor shared.Actor, targetUserID int64, disabled bool) (identity.User, error)
}

type UsersHandler struct {
	svc          UsersService
	cookieSecure bool
}

func NewUsersHandler(svc UsersService, cookieSecure bool) *UsersHandler {
	return &UsersHandler{
		svc:          svc,
		cookieSecure: cookieSecure,
	}
}

func (h *UsersHandler) RegisterRoutes(
	r chi.Router,
	requireAuth func(http.Handler) http.Handler,
	requireAdmin func(http.Handler) http.Handler,
) {
	r.Group(func(pr chi.Router) {
		pr.Use(requireAuth)
		pr.Get("/api/me", h.GetMe)
		pr.Patch("/api/me/profile", h.UpdateMyProfile)
		pr.Post("/api/me/password", h.ChangeMyPassword)
		pr.Get("/api/me/settings", h.GetMySettings)
		pr.Patch("/api/me/settings", h.UpdateMySettings)
		pr.Get("/api/me/sessions", h.ListMySessions)
		pr.Delete("/api/me/sessions/{sessionId}", h.RevokeMySession)
		pr.Post("/api/me/notifications/read", h.MarkNotificationsRead)
		pr.Get("/api/users/search", h.SearchUsers)
	})

	r.Group(func(ar chi.Router) {
		ar.Use(requireAuth, requireAdmin)
		ar.Get("/_admin/api/users", h.AdminListUsers)
		ar.Patch("/_admin/api/users/{userId}/role", h.AdminUpdateUserRole)
		ar.Patch("/_admin/api/users/{userId}/disabled", h.AdminSetUserDisabled)
	})
}

type updateProfileRequestDTO struct {
	FirstName  *string `json:"first_name"`
	SecondName *string `json:"second_name"`
}

type changePasswordRequestDTO struct {
	CurrentPassword string `json:"current_password"`
	NewPassword     string `json:"new_password"`
}

type settingsDTO struct {
	ID        int64  `json:"id"`
	Theme     string `json:"theme"`
	Palette   string `json:"palette"`
	CreatedAt string `json:"created_at"`
}

type updateSettingsRequestDTO struct {
	Theme   *string `json:"theme"`
	Palette *string `json:"palette"`
}

type userSessionDTO struct {
	ID         int64   `json:"id"`
	UserID     int64   `json:"user_id"`
	UserAgent  *string `json:"user_agent"`
	IPAddress  *string `json:"ip_address"`
	CreatedAt  string  `json:"created_at"`
	LastUsedAt string  `json:"last_used_at"`
	ExpiresAt  string  `json:"expires_at"`
}

type markNotificationsReadRequestDTO struct {
	ReadAt *string `json:"read_at"`
}

type markNotificationsReadResponseDTO struct {
	NotificationsReadAt string `json:"notifications_read_at"`
}

type updateUserRoleRequestDTO struct {
	SystemRole string `json:"system_role"`
}

type setUserDisabledRequestDTO struct {
	IsDisabled *bool `json:"is_disabled"`
}

type userDirectoryDTO struct {
	ID         int64   `json:"id"`
	Username   string  `json:"username"`
	FirstName  *string `json:"first_name"`
	SecondName *string `json:"second_name"`
}

func (h *UsersHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	user, err := h.svc.GetMe(r.Context(), actor)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapUserDTO(user))
}

func (h *UsersHandler) UpdateMyProfile(w http.ResponseWriter, r *http.Request) {
	var req updateProfileRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	user, err := h.svc.UpdateProfile(r.Context(), actor, appidentity.UpdateProfileCommand{
		FirstName:  req.FirstName,
		SecondName: req.SecondName,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapUserDTO(user))
}

func (h *UsersHandler) ChangeMyPassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	if err := h.svc.ChangePassword(r.Context(), actor, appidentity.ChangePasswordCommand{
		CurrentPassword: req.CurrentPassword,
		NewPassword:     req.NewPassword,
	}); err != nil {
		WriteError(w, err)
		return
	}
	clearSessionCookie(w, h.cookieSecure)
	WriteNoContent(w)
}

func (h *UsersHandler) GetMySettings(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	settings, err := h.svc.GetSettings(r.Context(), actor)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapSettingsDTO(settings))
}

func (h *UsersHandler) UpdateMySettings(w http.ResponseWriter, r *http.Request) {
	var req updateSettingsRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	cmd := appidentity.UpdateSettingsCommand{}
	if req.Theme != nil {
		t := identity.Theme(*req.Theme)
		cmd.Theme = &t
	}
	if req.Palette != nil {
		p := identity.Palette(*req.Palette)
		cmd.Palette = &p
	}
	actor := shared.ActorFromContext(r.Context())
	settings, err := h.svc.UpdateSettings(r.Context(), actor, cmd)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapSettingsDTO(settings))
}

func (h *UsersHandler) ListMySessions(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	sessions, err := h.svc.ListSessions(r.Context(), actor)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]userSessionDTO, 0, len(sessions))
	for _, s := range sessions {
		out = append(out, userSessionDTO{
			ID:         s.ID,
			UserID:     s.UserID,
			UserAgent:  s.UserAgent,
			IPAddress:  s.IPAddress,
			CreatedAt:  s.CreatedAt.UTC().Format(time.RFC3339),
			LastUsedAt: s.LastUsedAt.UTC().Format(time.RFC3339),
			ExpiresAt:  s.ExpiresAt.UTC().Format(time.RFC3339),
		})
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *UsersHandler) RevokeMySession(w http.ResponseWriter, r *http.Request) {
	sessionID, err := ParseInt64Param(r, "sessionId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	if err := h.svc.RevokeSession(r.Context(), actor, sessionID); err != nil {
		WriteError(w, err)
		return
	}
	WriteNoContent(w)
}

func (h *UsersHandler) MarkNotificationsRead(w http.ResponseWriter, r *http.Request) {
	var readAt *time.Time
	if r.Body != nil {
		var req markNotificationsReadRequestDTO
		dec := json.NewDecoder(io.LimitReader(r.Body, maxJSONBodyBytes))
		dec.DisallowUnknownFields()
		err := dec.Decode(&req)
		if err != nil && err != io.EOF {
			WriteError(w, &shared.ValidationError{Message: "invalid JSON body"})
			return
		}
		if err == nil && req.ReadAt != nil && strings.TrimSpace(*req.ReadAt) != "" {
			parsed, parseErr := time.Parse(time.RFC3339, *req.ReadAt)
			if parseErr != nil {
				WriteError(w, &shared.ValidationError{Field: "read_at", Message: "must be RFC3339 timestamp"})
				return
			}
			readAt = &parsed
		}
	}

	actor := shared.ActorFromContext(r.Context())
	updated, err := h.svc.MarkNotificationsRead(r.Context(), actor, readAt)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, markNotificationsReadResponseDTO{
		NotificationsReadAt: updated.UTC().Format(time.RFC3339),
	})
}

func (h *UsersHandler) SearchUsers(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	page := ParsePage(r, 15, 25)
	users, err := h.svc.SearchUsers(r.Context(), actor, q, page.Limit)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]userDirectoryDTO, 0, len(users))
	for _, u := range users {
		out = append(out, userDirectoryDTO{
			ID:         u.ID,
			Username:   u.Username,
			FirstName:  u.FirstName,
			SecondName: u.SecondName,
		})
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *UsersHandler) AdminListUsers(w http.ResponseWriter, r *http.Request) {
	var filter identity.ListUsersFilter
	filter.Page = ParsePage(r, 50, 200)

	if rawRole := strings.TrimSpace(r.URL.Query().Get("system_role")); rawRole != "" {
		role := shared.SystemRole(rawRole)
		filter.SystemRole = &role
	}
	if rawDisabled := strings.TrimSpace(r.URL.Query().Get("is_disabled")); rawDisabled != "" {
		b, err := strconv.ParseBool(rawDisabled)
		if err != nil {
			WriteError(w, &shared.ValidationError{Field: "is_disabled", Message: "must be a boolean"})
			return
		}
		filter.IsDisabled = &b
	}
	if rawSearch := strings.TrimSpace(r.URL.Query().Get("search")); rawSearch != "" {
		filter.Search = &rawSearch
	}

	actor := shared.ActorFromContext(r.Context())
	users, err := h.svc.AdminListUsers(r.Context(), actor, filter)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]userDTO, 0, len(users))
	for _, u := range users {
		out = append(out, mapUserDTO(u))
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *UsersHandler) AdminUpdateUserRole(w http.ResponseWriter, r *http.Request) {
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req updateUserRoleRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	user, err := h.svc.AdminUpdateUserRole(r.Context(), actor, userID, shared.SystemRole(req.SystemRole))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapUserDTO(user))
}

func (h *UsersHandler) AdminSetUserDisabled(w http.ResponseWriter, r *http.Request) {
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req setUserDisabledRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	if req.IsDisabled == nil {
		WriteError(w, &shared.ValidationError{Field: "is_disabled", Message: "is required"})
		return
	}
	actor := shared.ActorFromContext(r.Context())
	user, err := h.svc.AdminSetUserDisabled(r.Context(), actor, userID, *req.IsDisabled)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapUserDTO(user))
}

func mapSettingsDTO(s identity.Settings) settingsDTO {
	return settingsDTO{
		ID:        s.ID,
		Theme:     string(s.Theme),
		Palette:   string(s.Palette),
		CreatedAt: s.CreatedAt.UTC().Format(time.RFC3339),
	}
}
