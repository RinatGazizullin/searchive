package shared

import (
	"errors"
	"fmt"
	"time"
)

var (
	ErrNotFound                = errors.New("resource not found")
	ErrForbidden               = errors.New("access forbidden")
	ErrAccessDeniedRequestable = errors.New("access denied, requestable")
	ErrUnauthorized            = errors.New("unauthorized")
	ErrConflict                = errors.New("conflict")
	ErrValidation              = errors.New("validation failed")
	ErrQuotaExceeded           = errors.New("storage quota exceeded")
	ErrFileLocked              = errors.New("file is locked by another user")
	ErrInvalidTransition       = errors.New("invalid state transition")
	ErrRateLimited             = errors.New("rate limit exceeded")
	ErrCooldownActive          = errors.New("cooldown active")
	ErrStorageUnavailable      = errors.New("object storage unavailable")
	ErrUserDisabled            = errors.New("user account is disabled")
	ErrHierarchyCycle          = errors.New("folder hierarchy cycle detected")
	ErrFileTrashed             = errors.New("file or ancestor folder is trashed")
)

type ValidationError struct {
	Field   string
	Message string
}

func (e *ValidationError) Error() string {
	if e.Field == "" {
		return e.Message
	}
	return fmt.Sprintf("%s: %s", e.Field, e.Message)
}

func (e *ValidationError) Unwrap() error {
	return ErrValidation
}

type ConflictError struct {
	Constraint string
	Message    string
}

func (e *ConflictError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	return ErrConflict.Error()
}

func (e *ConflictError) Unwrap() error {
	return ErrConflict
}

type FileLockedError struct {
	FileID           int64
	LockedBy         int64
	LockedByUsername string
	ExpiresAt        time.Time
}

func (e *FileLockedError) Error() string {
	return fmt.Sprintf("file %d is locked by %s until %s", e.FileID, e.LockedByUsername, e.ExpiresAt.Format(time.RFC3339))
}

func (e *FileLockedError) Unwrap() error {
	return ErrFileLocked
}

type QuotaExceededError struct {
	OwnerID   int64
	Requested int64
	Available int64
}

func (e *QuotaExceededError) Error() string {
	return fmt.Sprintf("quota exceeded for user %d: requested %d bytes, available %d bytes", e.OwnerID, e.Requested, e.Available)
}

func (e *QuotaExceededError) Unwrap() error {
	return ErrQuotaExceeded
}

type CooldownError struct {
	RetryAfter time.Duration
	Until      time.Time
}

func (e *CooldownError) Error() string {
	return fmt.Sprintf("cooldown active until %s", e.Until.Format(time.RFC3339))
}

func (e *CooldownError) Unwrap() error {
	return ErrCooldownActive
}

type AccessDeniedRequestableError struct {
	ProjectID int64
	NodeID    *int64
}

func (e *AccessDeniedRequestableError) Error() string {
	return ErrAccessDeniedRequestable.Error()
}

func (e *AccessDeniedRequestableError) Unwrap() error {
	return ErrAccessDeniedRequestable
}
