package http

import (
	"errors"
	"net/http"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type ErrorDetail struct {
	Code    string         `json:"code"`
	Message string         `json:"message"`
	Details map[string]any `json:"details,omitempty"`
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}

func WriteError(w http.ResponseWriter, err error) {
	status, detail := mapDomainError(err)
	WriteJSON(w, status, ErrorResponse{Error: detail})
}

func mapDomainError(err error) (int, ErrorDetail) {
	var lockErr *shared.FileLockedError
	if errors.As(err, &lockErr) {
		return http.StatusLocked, ErrorDetail{
			Code:    "FILE_LOCKED",
			Message: lockErr.Error(),
			Details: map[string]any{
				"file_id":            lockErr.FileID,
				"locked_by":          lockErr.LockedBy,
				"locked_by_username": lockErr.LockedByUsername,
				"expires_at":         lockErr.ExpiresAt.Format(time.RFC3339),
			},
		}
	}

	var quotaErr *shared.QuotaExceededError
	if errors.As(err, &quotaErr) {
		return http.StatusRequestEntityTooLarge, ErrorDetail{
			Code:    "QUOTA_EXCEEDED",
			Message: quotaErr.Error(),
			Details: map[string]any{
				"owner_id":  quotaErr.OwnerID,
				"requested": quotaErr.Requested,
				"available": quotaErr.Available,
			},
		}
	}

	var cooldownErr *shared.CooldownError
	if errors.As(err, &cooldownErr) {
		return http.StatusTooManyRequests, ErrorDetail{
			Code:    "COOLDOWN_ACTIVE",
			Message: cooldownErr.Error(),
			Details: map[string]any{
				"retry_after_seconds": int64(cooldownErr.RetryAfter.Seconds()),
				"until":               cooldownErr.Until.Format(time.RFC3339),
			},
		}
	}

	var valErr *shared.ValidationError
	if errors.As(err, &valErr) {
		details := map[string]any{}
		if valErr.Field != "" {
			details["field"] = valErr.Field
		}
		return http.StatusBadRequest, ErrorDetail{
			Code:    "VALIDATION_ERROR",
			Message: valErr.Message,
			Details: details,
		}
	}

	var conflictErr *shared.ConflictError
	if errors.As(err, &conflictErr) {
		details := map[string]any{}
		if conflictErr.Constraint != "" {
			details["constraint"] = conflictErr.Constraint
		}
		return http.StatusConflict, ErrorDetail{
			Code:    "CONFLICT",
			Message: conflictErr.Error(),
			Details: details,
		}
	}

	var reqDeniedErr *shared.AccessDeniedRequestableError
	if errors.As(err, &reqDeniedErr) {
		details := map[string]any{
			"project_id": reqDeniedErr.ProjectID,
		}
		if reqDeniedErr.NodeID != nil {
			details["node_id"] = *reqDeniedErr.NodeID
		}
		return http.StatusForbidden, ErrorDetail{
			Code:    "ACCESS_DENIED_REQUESTABLE",
			Message: reqDeniedErr.Error(),
			Details: details,
		}
	}

	switch {
	case errors.Is(err, shared.ErrUnauthorized):
		return http.StatusUnauthorized, ErrorDetail{Code: "UNAUTHORIZED", Message: err.Error()}
	case errors.Is(err, shared.ErrAccessDeniedRequestable):
		return http.StatusForbidden, ErrorDetail{Code: "ACCESS_DENIED_REQUESTABLE", Message: err.Error()}
	case errors.Is(err, shared.ErrForbidden), errors.Is(err, shared.ErrUserDisabled):
		return http.StatusForbidden, ErrorDetail{Code: "FORBIDDEN", Message: err.Error()}
	case errors.Is(err, shared.ErrNotFound):
		return http.StatusNotFound, ErrorDetail{Code: "NOT_FOUND", Message: err.Error()}
	case errors.Is(err, shared.ErrConflict):
		return http.StatusConflict, ErrorDetail{Code: "CONFLICT", Message: err.Error()}
	case errors.Is(err, shared.ErrQuotaExceeded):
		return http.StatusRequestEntityTooLarge, ErrorDetail{Code: "QUOTA_EXCEEDED", Message: err.Error()}
	case errors.Is(err, shared.ErrFileLocked):
		return http.StatusLocked, ErrorDetail{Code: "FILE_LOCKED", Message: err.Error()}
	case errors.Is(err, shared.ErrInvalidTransition), errors.Is(err, shared.ErrFileTrashed), errors.Is(err, shared.ErrHierarchyCycle):
		return http.StatusConflict, ErrorDetail{Code: "INVALID_STATE", Message: err.Error()}
	case errors.Is(err, shared.ErrValidation):
		return http.StatusBadRequest, ErrorDetail{Code: "VALIDATION_ERROR", Message: err.Error()}
	case errors.Is(err, shared.ErrCooldownActive):
		return http.StatusTooManyRequests, ErrorDetail{Code: "COOLDOWN_ACTIVE", Message: err.Error()}
	case errors.Is(err, shared.ErrRateLimited):
		return http.StatusTooManyRequests, ErrorDetail{Code: "RATE_LIMITED", Message: err.Error()}
	case errors.Is(err, shared.ErrStorageUnavailable):
		return http.StatusServiceUnavailable, ErrorDetail{Code: "STORAGE_UNAVAILABLE", Message: err.Error()}
	default:
		return http.StatusInternalServerError, ErrorDetail{Code: "INTERNAL_ERROR", Message: "internal server error"}
	}
}
