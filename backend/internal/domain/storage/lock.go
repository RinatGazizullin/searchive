package storage

import (
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type LockStatus string

const (
	LockStatusActive   LockStatus = "active"
	LockStatusReleased LockStatus = "released"
	LockStatusExpired  LockStatus = "expired"
)

const (
	DefaultLockTTL = 2 * time.Hour
	MaxLockTTL     = 24 * time.Hour
)

type FileLock struct {
	ID               int64
	FileID           int64
	LockedBy         int64
	LockedByUsername string
	Status           LockStatus
	CreatedAt        time.Time
	ExpiresAt        time.Time
}

func (l FileLock) IsActiveAt(now time.Time) bool {
	return l.Status == LockStatusActive && l.ExpiresAt.After(now)
}

func (l FileLock) IsHeldByOther(userID int64, now time.Time) bool {
	return l.IsActiveAt(now) && l.LockedBy != userID
}

func (l FileLock) ToError() *shared.FileLockedError {
	return &shared.FileLockedError{
		FileID:           l.FileID,
		LockedBy:         l.LockedBy,
		LockedByUsername: l.LockedByUsername,
		ExpiresAt:        l.ExpiresAt,
	}
}
