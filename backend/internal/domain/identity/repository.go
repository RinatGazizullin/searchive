package identity

import (
	"context"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type Repository interface {
	CreateUser(ctx context.Context, input CreateUserInput) (User, error)
	GetUserByID(ctx context.Context, id int64) (User, error)
	GetUserByUsername(ctx context.Context, username string) (User, error)
	ListUsers(ctx context.Context, filter ListUsersFilter) ([]User, error)
	UpdateUserProfile(ctx context.Context, userID int64, firstName, secondName *string) (User, error)
	UpdateUserPassword(ctx context.Context, userID int64, passwordHash string) error
	UpdateUserSystemRole(ctx context.Context, userID int64, role shared.SystemRole) (User, error)
	SetUserDisabled(ctx context.Context, userID int64, disabled bool) (User, error)
	MarkNotificationsRead(ctx context.Context, userID int64, readAt *time.Time) (time.Time, error)
	GetUserSettings(ctx context.Context, userID int64) (Settings, error)
	UpdateUserSettings(ctx context.Context, userID int64, theme *Theme, palette *Palette) (Settings, error)
	CreateUserSession(ctx context.Context, input CreateSessionInput) (Session, error)
	GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (ActiveSession, error)
	ListActiveUserSessions(ctx context.Context, userID int64) ([]Session, error)
	TouchUserSession(ctx context.Context, sessionID int64) error
	RevokeUserSession(ctx context.Context, sessionID int64) error
	RevokeUserSessionByTokenHash(ctx context.Context, tokenHash string) error
	RevokeAllUserSessions(ctx context.Context, userID int64) error
	UpsertBaseQuota(ctx context.Context, userID int64, capacity int64) (Quota, error)
	AddTemporaryQuota(ctx context.Context, userID int64, capacity int64, expiresAt time.Time) (Quota, error)
	DeleteQuota(ctx context.Context, quotaID int64) error
	ListUserQuotas(ctx context.Context, userID int64) ([]Quota, error)
	GetUserQuotaSummary(ctx context.Context, userID int64) (QuotaSummary, error)
	LockUserForQuota(ctx context.Context, userID int64) error
}

type PasswordHasher interface {
	Hash(password string) (string, error)
	Verify(hash, password string) bool
}

type TokenGenerator interface {
	GenerateSessionToken() (string, error)
	HashToken(token string) string
}
