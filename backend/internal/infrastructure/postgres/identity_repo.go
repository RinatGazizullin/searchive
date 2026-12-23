package postgres

import (
	"context"
	"net"
	"net/netip"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	db "github.com/RinatGazizullin/searchive/backend/internal/repository/sqlc"
)

type IdentityRepository struct {
	pool *pgxpool.Pool
}

var _ identity.Repository = (*IdentityRepository)(nil)

func NewIdentityRepository(pool *pgxpool.Pool) *IdentityRepository {
	return &IdentityRepository{pool: pool}
}

func (r *IdentityRepository) CreateUser(ctx context.Context, input identity.CreateUserInput) (identity.User, error) {
	var sysRole db.NullSystemRoleType
	if input.SystemRole != nil {
		sysRole = db.NullSystemRoleType{
			SystemRoleType: db.SystemRoleType(*input.SystemRole),
			Valid:          true,
		}
	}
	row, err := QueriesFromContext(ctx, r.pool).CreateUser(ctx, db.CreateUserParams{
		Username:     input.Username,
		PasswordHash: input.PasswordHash,
		FirstName:    idToPGText(input.FirstName),
		SecondName:   idToPGText(input.SecondName),
		SystemRole:   sysRole,
	})
	if err != nil {
		return identity.User{}, MapError(err)
	}
	return mapAppUser(row), nil
}

func (r *IdentityRepository) GetUserByID(ctx context.Context, id int64) (identity.User, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetUserByID(ctx, id)
	if err != nil {
		return identity.User{}, MapError(err)
	}
	return mapAppUser(row), nil
}

func (r *IdentityRepository) GetUserByUsername(ctx context.Context, username string) (identity.User, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetUserByUsername(ctx, username)
	if err != nil {
		return identity.User{}, MapError(err)
	}
	return mapAppUser(row), nil
}

func (r *IdentityRepository) ListUsers(ctx context.Context, filter identity.ListUsersFilter) ([]identity.User, error) {
	page := filter.Page.Normalize(50, 200)
	var sysRole db.NullSystemRoleType
	if filter.SystemRole != nil {
		sysRole = db.NullSystemRoleType{
			SystemRoleType: db.SystemRoleType(*filter.SystemRole),
			Valid:          true,
		}
	}
	var isDisabled pgtype.Bool
	if filter.IsDisabled != nil {
		isDisabled = pgtype.Bool{Bool: *filter.IsDisabled, Valid: true}
	}

	rows, err := QueriesFromContext(ctx, r.pool).ListUsers(ctx, db.ListUsersParams{
		SystemRole:  sysRole,
		IsDisabled:  isDisabled,
		Search:      idToPGText(filter.Search),
		OffsetCount: page.Offset,
		LimitCount:  page.Limit,
	})
	if err != nil {
		return nil, MapError(err)
	}

	users := make([]identity.User, 0, len(rows))
	for _, row := range rows {
		users = append(users, identity.User{
			ID:                  row.ID,
			Username:            row.Username,
			CreatedAt:           row.CreatedAt.Time,
			FirstName:           idFromPGText(row.FirstName),
			SecondName:          idFromPGText(row.SecondName),
			SystemRole:          shared.SystemRole(row.SystemRole),
			IsDisabled:          row.IsDisabled,
			SettingsID:          idFromPGInt8(row.SettingsID),
			NotificationsReadAt: row.NotificationsReadAt.Time,
		})
	}
	return users, nil
}

func (r *IdentityRepository) UpdateUserProfile(ctx context.Context, userID int64, firstName, secondName *string) (identity.User, error) {
	row, err := QueriesFromContext(ctx, r.pool).UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		FirstName:  idToPGText(firstName),
		SecondName: idToPGText(secondName),
		ID:         userID,
	})
	if err != nil {
		return identity.User{}, MapError(err)
	}
	return identity.User{
		ID:                  row.ID,
		Username:            row.Username,
		CreatedAt:           row.CreatedAt.Time,
		FirstName:           idFromPGText(row.FirstName),
		SecondName:          idFromPGText(row.SecondName),
		SystemRole:          shared.SystemRole(row.SystemRole),
		IsDisabled:          row.IsDisabled,
		SettingsID:          idFromPGInt8(row.SettingsID),
		NotificationsReadAt: row.NotificationsReadAt.Time,
	}, nil
}

func (r *IdentityRepository) UpdateUserPassword(ctx context.Context, userID int64, passwordHash string) error {
	err := QueriesFromContext(ctx, r.pool).UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
		PasswordHash: passwordHash,
		ID:           userID,
	})
	return MapError(err)
}

func (r *IdentityRepository) UpdateUserSystemRole(ctx context.Context, userID int64, role shared.SystemRole) (identity.User, error) {
	row, err := QueriesFromContext(ctx, r.pool).UpdateUserSystemRole(ctx, db.UpdateUserSystemRoleParams{
		SystemRole: db.SystemRoleType(role),
		ID:         userID,
	})
	if err != nil {
		return identity.User{}, MapError(err)
	}
	return identity.User{
		ID:                  row.ID,
		Username:            row.Username,
		CreatedAt:           row.CreatedAt.Time,
		FirstName:           idFromPGText(row.FirstName),
		SecondName:          idFromPGText(row.SecondName),
		SystemRole:          shared.SystemRole(row.SystemRole),
		IsDisabled:          row.IsDisabled,
		SettingsID:          idFromPGInt8(row.SettingsID),
		NotificationsReadAt: row.NotificationsReadAt.Time,
	}, nil
}

func (r *IdentityRepository) SetUserDisabled(ctx context.Context, userID int64, disabled bool) (identity.User, error) {
	row, err := QueriesFromContext(ctx, r.pool).SetUserDisabled(ctx, db.SetUserDisabledParams{
		IsDisabled: disabled,
		ID:         userID,
	})
	if err != nil {
		return identity.User{}, MapError(err)
	}
	return identity.User{
		ID:                  row.ID,
		Username:            row.Username,
		CreatedAt:           row.CreatedAt.Time,
		FirstName:           idFromPGText(row.FirstName),
		SecondName:          idFromPGText(row.SecondName),
		SystemRole:          shared.SystemRole(row.SystemRole),
		IsDisabled:          row.IsDisabled,
		SettingsID:          idFromPGInt8(row.SettingsID),
		NotificationsReadAt: row.NotificationsReadAt.Time,
	}, nil
}

func (r *IdentityRepository) MarkNotificationsRead(ctx context.Context, userID int64, readAt *time.Time) (time.Time, error) {
	ts, err := QueriesFromContext(ctx, r.pool).MarkNotificationsRead(ctx, db.MarkNotificationsReadParams{
		ReadAt: idToPGTimestamptz(readAt),
		ID:     userID,
	})
	if err != nil {
		return time.Time{}, MapError(err)
	}
	return ts.Time, nil
}

func (r *IdentityRepository) GetUserSettings(ctx context.Context, userID int64) (identity.Settings, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetUserSettings(ctx, userID)
	if err != nil {
		return identity.Settings{}, MapError(err)
	}
	return identity.Settings{
		ID:        row.ID,
		Theme:     identity.Theme(row.Theme),
		Palette:   identity.Palette(row.Palette),
		CreatedAt: row.CreatedAt.Time,
	}, nil
}

func (r *IdentityRepository) UpdateUserSettings(ctx context.Context, userID int64, theme *identity.Theme, palette *identity.Palette) (identity.Settings, error) {
	params := db.UpdateUserSettingsParams{
		UserID: userID,
	}
	if theme != nil {
		params.Theme = db.NullThemeType{ThemeType: db.ThemeType(*theme), Valid: true}
	}
	if palette != nil {
		params.Palette = db.NullPaletteType{PaletteType: db.PaletteType(*palette), Valid: true}
	}
	row, err := QueriesFromContext(ctx, r.pool).UpdateUserSettings(ctx, params)
	if err != nil {
		return identity.Settings{}, MapError(err)
	}
	return identity.Settings{
		ID:        row.ID,
		Theme:     identity.Theme(row.Theme),
		Palette:   identity.Palette(row.Palette),
		CreatedAt: row.CreatedAt.Time,
	}, nil
}

func (r *IdentityRepository) CreateUserSession(ctx context.Context, input identity.CreateSessionInput) (identity.Session, error) {
	row, err := QueriesFromContext(ctx, r.pool).CreateUserSession(ctx, db.CreateUserSessionParams{
		UserID:    input.UserID,
		TokenHash: input.TokenHash,
		UserAgent: idToPGText(input.UserAgent),
		IpAddress: parseNetipAddr(input.IPAddress),
		ExpiresAt: pgtype.Timestamptz{Time: input.ExpiresAt, Valid: true},
	})
	if err != nil {
		return identity.Session{}, MapError(err)
	}
	return mapUserSession(row), nil
}

func (r *IdentityRepository) GetActiveSessionByTokenHash(ctx context.Context, tokenHash string) (identity.ActiveSession, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetActiveSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		return identity.ActiveSession{}, MapError(err)
	}
	return identity.ActiveSession{
		Session: identity.Session{
			ID:         row.ID,
			UserID:     row.UserID,
			TokenHash:  row.TokenHash,
			UserAgent:  idFromPGText(row.UserAgent),
			IPAddress:  formatNetipAddr(row.IpAddress),
			CreatedAt:  row.CreatedAt.Time,
			LastUsedAt: row.LastUsedAt.Time,
			ExpiresAt:  row.ExpiresAt.Time,
		},
		Username:            row.Username,
		SystemRole:          shared.SystemRole(row.SystemRole),
		IsDisabled:          row.IsDisabled,
		NotificationsReadAt: row.NotificationsReadAt.Time,
	}, nil
}

func (r *IdentityRepository) ListActiveUserSessions(ctx context.Context, userID int64) ([]identity.Session, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListActiveUserSessions(ctx, userID)
	if err != nil {
		return nil, MapError(err)
	}
	sessions := make([]identity.Session, 0, len(rows))
	for _, row := range rows {
		sessions = append(sessions, identity.Session{
			ID:         row.ID,
			UserID:     row.UserID,
			UserAgent:  idFromPGText(row.UserAgent),
			IPAddress:  formatNetipAddr(row.IpAddress),
			CreatedAt:  row.CreatedAt.Time,
			LastUsedAt: row.LastUsedAt.Time,
			ExpiresAt:  row.ExpiresAt.Time,
		})
	}
	return sessions, nil
}

func (r *IdentityRepository) TouchUserSession(ctx context.Context, sessionID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).TouchUserSession(ctx, sessionID))
}

func (r *IdentityRepository) RevokeUserSession(ctx context.Context, sessionID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).RevokeUserSession(ctx, sessionID))
}

func (r *IdentityRepository) RevokeUserSessionByTokenHash(ctx context.Context, tokenHash string) error {
	return MapError(QueriesFromContext(ctx, r.pool).RevokeUserSessionByTokenHash(ctx, tokenHash))
}

func (r *IdentityRepository) RevokeAllUserSessions(ctx context.Context, userID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).RevokeAllUserSessions(ctx, userID))
}

func (r *IdentityRepository) UpsertBaseQuota(ctx context.Context, userID int64, capacity int64) (identity.Quota, error) {
	row, err := QueriesFromContext(ctx, r.pool).UpsertBaseQuota(ctx, db.UpsertBaseQuotaParams{
		UserID:   userID,
		Capacity: capacity,
	})
	if err != nil {
		return identity.Quota{}, MapError(err)
	}
	return mapQuota(row), nil
}

func (r *IdentityRepository) AddTemporaryQuota(ctx context.Context, userID int64, capacity int64, expiresAt time.Time) (identity.Quota, error) {
	row, err := QueriesFromContext(ctx, r.pool).AddTemporaryQuota(ctx, db.AddTemporaryQuotaParams{
		UserID:    userID,
		Capacity:  capacity,
		ExpiresAt: pgtype.Timestamptz{Time: expiresAt, Valid: true},
	})
	if err != nil {
		return identity.Quota{}, MapError(err)
	}
	return mapQuota(row), nil
}

func (r *IdentityRepository) DeleteQuota(ctx context.Context, quotaID int64) error {
	return MapError(QueriesFromContext(ctx, r.pool).DeleteQuota(ctx, quotaID))
}

func (r *IdentityRepository) ListUserQuotas(ctx context.Context, userID int64) ([]identity.Quota, error) {
	rows, err := QueriesFromContext(ctx, r.pool).ListUserQuotas(ctx, userID)
	if err != nil {
		return nil, MapError(err)
	}
	quotas := make([]identity.Quota, 0, len(rows))
	for _, row := range rows {
		quotas = append(quotas, mapQuota(row))
	}
	return quotas, nil
}

func (r *IdentityRepository) GetUserQuotaSummary(ctx context.Context, userID int64) (identity.QuotaSummary, error) {
	row, err := QueriesFromContext(ctx, r.pool).GetUserQuotaSummary(ctx, userID)
	if err != nil {
		return identity.QuotaSummary{}, MapError(err)
	}
	return identity.QuotaSummary{
		TotalCapacity:  row.TotalCapacity,
		UsedBytes:      row.UsedBytes,
		ReservedBytes:  row.ReservedBytes,
		AvailableBytes: row.AvailableBytes,
	}, nil
}

func (r *IdentityRepository) LockUserForQuota(ctx context.Context, userID int64) error {
	_, err := QueriesFromContext(ctx, r.pool).LockUserForQuota(ctx, userID)
	return MapError(err)
}

func mapAppUser(row db.AppUser) identity.User {
	return identity.User{
		ID:                  row.ID,
		Username:            row.Username,
		PasswordHash:        row.PasswordHash,
		CreatedAt:           row.CreatedAt.Time,
		FirstName:           idFromPGText(row.FirstName),
		SecondName:          idFromPGText(row.SecondName),
		SystemRole:          shared.SystemRole(row.SystemRole),
		IsDisabled:          row.IsDisabled,
		SettingsID:          idFromPGInt8(row.SettingsID),
		NotificationsReadAt: row.NotificationsReadAt.Time,
	}
}

func mapUserSession(row db.UserSession) identity.Session {
	return identity.Session{
		ID:         row.ID,
		UserID:     row.UserID,
		TokenHash:  row.TokenHash,
		UserAgent:  idFromPGText(row.UserAgent),
		IPAddress:  formatNetipAddr(row.IpAddress),
		CreatedAt:  row.CreatedAt.Time,
		LastUsedAt: row.LastUsedAt.Time,
		ExpiresAt:  row.ExpiresAt.Time,
		RevokedAt:  idFromPGTimestamptz(row.RevokedAt),
	}
}

func mapQuota(row db.Quota) identity.Quota {
	return identity.Quota{
		ID:        row.ID,
		UserID:    row.UserID,
		Capacity:  row.Capacity,
		ExpiresAt: idFromPGTimestamptz(row.ExpiresAt),
	}
}

func idToPGText(v *string) pgtype.Text {
	if v == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *v, Valid: true}
}

func idFromPGText(v pgtype.Text) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func idFromPGInt8(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	n := v.Int64
	return &n
}

func idToPGTimestamptz(v *time.Time) pgtype.Timestamptz {
	if v == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *v, Valid: true}
}

func idFromPGTimestamptz(v pgtype.Timestamptz) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

func parseNetipAddr(raw *string) *netip.Addr {
	if raw == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*raw)
	if trimmed == "" {
		return nil
	}
	if host, _, err := net.SplitHostPort(trimmed); err == nil {
		trimmed = host
	}
	addr, err := netip.ParseAddr(trimmed)
	if err != nil {
		return nil
	}
	return &addr
}

func formatNetipAddr(addr *netip.Addr) *string {
	if addr == nil || !addr.IsValid() {
		return nil
	}
	s := addr.String()
	return &s
}
