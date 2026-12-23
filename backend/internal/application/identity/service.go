package identity

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	DefaultBaseQuotaBytes int64 = 2 * 1024 * 1024 * 1024
	GambleWinBonusBytes   int64 = 2 * 1024 * 1024 * 1024
	DefaultSessionTTL           = 720 * time.Hour
)

type Config struct {
	DefaultQuotaBytes int64
	SessionTTL        time.Duration
}

type Service struct {
	repo     identity.Repository
	tx       application.TxManager
	hasher   identity.PasswordHasher
	tokens   identity.TokenGenerator
	activity application.ActivityRecorder
	cfg      Config
	now      func() time.Time
}

var _ application.QuotaReader = (*Service)(nil)

func NewService(
	repo identity.Repository,
	tx application.TxManager,
	hasher identity.PasswordHasher,
	tokens identity.TokenGenerator,
	activity application.ActivityRecorder,
	cfg Config,
) *Service {
	if cfg.DefaultQuotaBytes <= 0 {
		cfg.DefaultQuotaBytes = DefaultBaseQuotaBytes
	}
	if cfg.SessionTTL <= 0 {
		cfg.SessionTTL = DefaultSessionTTL
	}
	return &Service{
		repo:     repo,
		tx:       tx,
		hasher:   hasher,
		tokens:   tokens,
		activity: activity,
		cfg:      cfg,
		now:      time.Now,
	}
}

type RegisterCommand struct {
	Username   string
	Password   string
	FirstName  *string
	SecondName *string
	UserAgent  *string
	IPAddress  *string
}

type LoginCommand struct {
	Username  string
	Password  string
	UserAgent *string
	IPAddress *string
}

type AuthResult struct {
	User      identity.User
	Token     string
	ExpiresAt time.Time
}

type UpdateProfileCommand struct {
	FirstName  *string
	SecondName *string
}

type ChangePasswordCommand struct {
	CurrentPassword string
	NewPassword     string
}

type UpdateSettingsCommand struct {
	Theme   *identity.Theme
	Palette *identity.Palette
}

type AdminUserQuotasResult struct {
	Summary application.QuotaSummary
	Quotas  []identity.Quota
}

type AdminQuotaUpdateResult struct {
	Quota     identity.Quota
	Summary   application.QuotaSummary
	OverQuota bool
}

func (s *Service) Register(ctx context.Context, cmd RegisterCommand) (AuthResult, error) {
	username, err := identity.ValidateUsername(cmd.Username)
	if err != nil {
		return AuthResult{}, err
	}
	if err := identity.ValidatePassword(cmd.Password); err != nil {
		return AuthResult{}, err
	}
	firstName, err := identity.NormalizeOptionalName("first_name", cmd.FirstName)
	if err != nil {
		return AuthResult{}, err
	}
	secondName, err := identity.NormalizeOptionalName("second_name", cmd.SecondName)
	if err != nil {
		return AuthResult{}, err
	}

	passwordHash, err := s.hasher.Hash(cmd.Password)
	if err != nil {
		return AuthResult{}, err
	}
	rawToken, err := s.tokens.GenerateSessionToken()
	if err != nil {
		return AuthResult{}, err
	}
	tokenHash := s.tokens.HashToken(rawToken)
	expiresAt := s.now().UTC().Add(s.cfg.SessionTTL)

	var user identity.User
	var session identity.Session
	userRole := shared.SystemRoleUser

	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		created, err := s.repo.CreateUser(txCtx, identity.CreateUserInput{
			Username:     username,
			PasswordHash: passwordHash,
			FirstName:    firstName,
			SecondName:   secondName,
			SystemRole:   &userRole,
		})
		if err != nil {
			return err
		}
		if _, err := s.repo.UpsertBaseQuota(txCtx, created.ID, s.cfg.DefaultQuotaBytes); err != nil {
			return err
		}
		sess, err := s.repo.CreateUserSession(txCtx, identity.CreateSessionInput{
			UserID:    created.ID,
			TokenHash: tokenHash,
			UserAgent: cmd.UserAgent,
			IPAddress: cmd.IPAddress,
			ExpiresAt: expiresAt,
		})
		if err != nil {
			return err
		}
		user = created
		session = sess
		return nil
	})
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:      user,
		Token:     rawToken,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

func (s *Service) Login(ctx context.Context, cmd LoginCommand) (AuthResult, error) {
	username := strings.TrimSpace(cmd.Username)
	if username == "" || cmd.Password == "" {
		return AuthResult{}, shared.ErrUnauthorized
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return AuthResult{}, shared.ErrUnauthorized
		}
		return AuthResult{}, err
	}
	if !s.hasher.Verify(user.PasswordHash, cmd.Password) {
		if user.SystemRole == shared.SystemRoleAdmin {
			s.recordAdminLogin(ctx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, false, "invalid_credentials")
		}
		return AuthResult{}, shared.ErrUnauthorized
	}
	if user.IsDisabled {
		if user.SystemRole == shared.SystemRoleAdmin {
			s.recordAdminLogin(ctx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, false, "user_disabled")
		}
		return AuthResult{}, shared.ErrUserDisabled
	}

	rawToken, err := s.tokens.GenerateSessionToken()
	if err != nil {
		return AuthResult{}, err
	}
	tokenHash := s.tokens.HashToken(rawToken)
	expiresAt := s.now().UTC().Add(s.cfg.SessionTTL)

	session, err := s.repo.CreateUserSession(ctx, identity.CreateSessionInput{
		UserID:    user.ID,
		TokenHash: tokenHash,
		UserAgent: cmd.UserAgent,
		IPAddress: cmd.IPAddress,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return AuthResult{}, err
	}
	if user.SystemRole == shared.SystemRoleAdmin {
		s.recordAdminLogin(ctx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, true, "ok")
	}

	return AuthResult{
		User:      user,
		Token:     rawToken,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

func (s *Service) AdminLogin(ctx context.Context, cmd LoginCommand) (AuthResult, error) {
	username := strings.TrimSpace(cmd.Username)
	if username == "" || cmd.Password == "" {
		s.recordAdminLogin(ctx, nil, username, cmd.IPAddress, cmd.UserAgent, false, "invalid_credentials")
		return AuthResult{}, shared.ErrUnauthorized
	}

	user, err := s.repo.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			s.recordAdminLogin(ctx, nil, username, cmd.IPAddress, cmd.UserAgent, false, "invalid_credentials")
			return AuthResult{}, shared.ErrUnauthorized
		}
		return AuthResult{}, err
	}
	if !s.hasher.Verify(user.PasswordHash, cmd.Password) {
		s.recordAdminLogin(ctx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, false, "invalid_credentials")
		return AuthResult{}, shared.ErrUnauthorized
	}
	if user.IsDisabled {
		s.recordAdminLogin(ctx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, false, "user_disabled")
		return AuthResult{}, shared.ErrUserDisabled
	}
	if user.SystemRole != shared.SystemRoleAdmin {
		s.recordAdminLogin(ctx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, false, "insufficient_role")
		return AuthResult{}, shared.ErrForbidden
	}

	rawToken, err := s.tokens.GenerateSessionToken()
	if err != nil {
		return AuthResult{}, err
	}
	tokenHash := s.tokens.HashToken(rawToken)
	expiresAt := s.now().UTC().Add(s.cfg.SessionTTL)

	var session identity.Session
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		sess, err := s.repo.CreateUserSession(txCtx, identity.CreateSessionInput{
			UserID:    user.ID,
			TokenHash: tokenHash,
			UserAgent: cmd.UserAgent,
			IPAddress: cmd.IPAddress,
			ExpiresAt: expiresAt,
		})
		if err != nil {
			return err
		}
		if err := s.recordAdminLoginErr(txCtx, &user.ID, user.Username, cmd.IPAddress, cmd.UserAgent, true, "ok"); err != nil {
			return err
		}
		session = sess
		return nil
	})
	if err != nil {
		return AuthResult{}, err
	}

	return AuthResult{
		User:      user,
		Token:     rawToken,
		ExpiresAt: session.ExpiresAt,
	}, nil
}

func (s *Service) AuthenticateSession(ctx context.Context, rawToken string) (shared.Actor, error) {
	if strings.TrimSpace(rawToken) == "" {
		return shared.Actor{}, shared.ErrUnauthorized
	}
	tokenHash := s.tokens.HashToken(rawToken)
	sess, err := s.repo.GetActiveSessionByTokenHash(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return shared.Actor{}, shared.ErrUnauthorized
		}
		return shared.Actor{}, err
	}
	if sess.IsDisabled {
		return shared.Actor{}, shared.ErrUserDisabled
	}
	_ = s.repo.TouchUserSession(ctx, sess.ID)
	return shared.Actor{
		UserID:        sess.UserID,
		Username:      sess.Username,
		SystemRole:    sess.SystemRole,
		SessionID:     sess.ID,
		Authenticated: true,
	}, nil
}

func (s *Service) Logout(ctx context.Context, actor shared.Actor, rawToken string) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	if actor.SessionID > 0 {
		return s.repo.RevokeUserSession(ctx, actor.SessionID)
	}
	if strings.TrimSpace(rawToken) != "" {
		return s.repo.RevokeUserSessionByTokenHash(ctx, s.tokens.HashToken(rawToken))
	}
	return nil
}

func (s *Service) GetMe(ctx context.Context, actor shared.Actor) (identity.User, error) {
	if !actor.Authenticated {
		return identity.User{}, shared.ErrUnauthorized
	}
	return s.repo.GetUserByID(ctx, actor.UserID)
}

func (s *Service) UpdateProfile(ctx context.Context, actor shared.Actor, cmd UpdateProfileCommand) (identity.User, error) {
	if !actor.Authenticated {
		return identity.User{}, shared.ErrUnauthorized
	}
	firstName, err := identity.NormalizeOptionalName("first_name", cmd.FirstName)
	if err != nil {
		return identity.User{}, err
	}
	secondName, err := identity.NormalizeOptionalName("second_name", cmd.SecondName)
	if err != nil {
		return identity.User{}, err
	}
	return s.repo.UpdateUserProfile(ctx, actor.UserID, firstName, secondName)
}

func (s *Service) ChangePassword(ctx context.Context, actor shared.Actor, cmd ChangePasswordCommand) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	if cmd.CurrentPassword == "" {
		return &shared.ValidationError{Field: "current_password", Message: "is required"}
	}
	if err := identity.ValidatePassword(cmd.NewPassword); err != nil {
		return &shared.ValidationError{Field: "new_password", Message: err.Error()}
	}

	user, err := s.repo.GetUserByID(ctx, actor.UserID)
	if err != nil {
		return err
	}
	if !s.hasher.Verify(user.PasswordHash, cmd.CurrentPassword) {
		return shared.ErrUnauthorized
	}

	newHash, err := s.hasher.Hash(cmd.NewPassword)
	if err != nil {
		return err
	}

	return s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repo.UpdateUserPassword(txCtx, actor.UserID, newHash); err != nil {
			return err
		}
		return s.repo.RevokeAllUserSessions(txCtx, actor.UserID)
	})
}

func (s *Service) GetSettings(ctx context.Context, actor shared.Actor) (identity.Settings, error) {
	if !actor.Authenticated {
		return identity.Settings{}, shared.ErrUnauthorized
	}
	return s.repo.GetUserSettings(ctx, actor.UserID)
}

func (s *Service) UpdateSettings(ctx context.Context, actor shared.Actor, cmd UpdateSettingsCommand) (identity.Settings, error) {
	if !actor.Authenticated {
		return identity.Settings{}, shared.ErrUnauthorized
	}
	if cmd.Theme == nil && cmd.Palette == nil {
		return identity.Settings{}, &shared.ValidationError{Message: "at least one of theme or palette must be provided"}
	}
	if cmd.Theme != nil && !cmd.Theme.Valid() {
		return identity.Settings{}, &shared.ValidationError{Field: "theme", Message: "must be system, light, or dark"}
	}
	if cmd.Palette != nil && !cmd.Palette.Valid() {
		return identity.Settings{}, &shared.ValidationError{Field: "palette", Message: "invalid color palette"}
	}
	return s.repo.UpdateUserSettings(ctx, actor.UserID, cmd.Theme, cmd.Palette)
}

func (s *Service) ListSessions(ctx context.Context, actor shared.Actor) ([]identity.Session, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	return s.repo.ListActiveUserSessions(ctx, actor.UserID)
}

func (s *Service) RevokeSession(ctx context.Context, actor shared.Actor, sessionID int64) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	if sessionID <= 0 {
		return &shared.ValidationError{Field: "session_id", Message: "must be positive"}
	}
	sessions, err := s.repo.ListActiveUserSessions(ctx, actor.UserID)
	if err != nil {
		return err
	}
	owned := false
	for _, sess := range sessions {
		if sess.ID == sessionID {
			owned = true
			break
		}
	}
	if !owned {
		return shared.ErrNotFound
	}
	return s.repo.RevokeUserSession(ctx, sessionID)
}

func (s *Service) MarkNotificationsRead(ctx context.Context, actor shared.Actor, readAt *time.Time) (time.Time, error) {
	if !actor.Authenticated {
		return time.Time{}, shared.ErrUnauthorized
	}
	return s.repo.MarkNotificationsRead(ctx, actor.UserID, readAt)
}

func (s *Service) GetMyQuota(ctx context.Context, actor shared.Actor) (application.QuotaSummary, error) {
	if !actor.Authenticated {
		return application.QuotaSummary{}, shared.ErrUnauthorized
	}
	return s.GetUserQuotaSummary(ctx, actor.UserID)
}

func (s *Service) ListMyQuotas(ctx context.Context, actor shared.Actor) ([]identity.Quota, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	quotas, err := s.repo.ListUserQuotas(ctx, actor.UserID)
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	active := make([]identity.Quota, 0, len(quotas))
	for _, q := range quotas {
		if q.ExpiresAt == nil || q.ExpiresAt.After(now) {
			active = append(active, q)
		}
	}
	return active, nil
}

type GambleSlotResult struct {
	Reels            [3]int
	Outcome          string
	Won              bool
	Multiplier       float64
	PreviousCapacity int64
	NewCapacity      int64
	Summary          application.QuotaSummary
}

type GambleRouletteResult struct {
	Ball   int
	Hit    bool
	Banned bool
}

var gambleSymbolMultipliers = [7]float64{
	1.2,
	1.3,
	1.5,
	1.75,
	2.0,
	3.0,
	0.5,
}

const minGambleBaseQuotaBytes int64 = 1024 * 1024

func cryptoRandInt(max int) int {
	if max <= 1 {
		return 0
	}
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		return 0
	}
	return int(n.Int64())
}

func pickWeightedWinSymbol() int {
	r := cryptoRandInt(100)
	switch {
	case r < 28:
		return 0
	case r < 52:
		return 1
	case r < 72:
		return 2
	case r < 86:
		return 3
	case r < 96:
		return 4
	default:
		return 5
	}
}

func (s *Service) GambleSlot(ctx context.Context, actor shared.Actor) (GambleSlotResult, error) {
	if !actor.Authenticated {
		return GambleSlotResult{}, shared.ErrUnauthorized
	}

	const symbolCount = 7
	const bombSymbol = 6

	roll := cryptoRandInt(100)
	var (
		outcome    string
		reels      [3]int
		multiplier float64
	)

	switch {
	case roll < 35:
		sym := pickWeightedWinSymbol()
		outcome = "win"
		reels = [3]int{sym, sym, sym}
		multiplier = gambleSymbolMultipliers[sym]
	case roll < 45:
		outcome = "bomb"
		reels = [3]int{bombSymbol, bombSymbol, bombSymbol}
		multiplier = gambleSymbolMultipliers[bombSymbol]
	default:
		outcome = "miss"
		multiplier = 1.0
		if cryptoRandInt(100) < 45 {
			sym := cryptoRandInt(symbolCount)
			other := (sym + 1 + cryptoRandInt(symbolCount-1)) % symbolCount
			reels = [3]int{sym, sym, other}
		} else {
			a := cryptoRandInt(symbolCount)
			b := (a + 1 + cryptoRandInt(symbolCount-1)) % symbolCount
			c := cryptoRandInt(symbolCount)
			reels = [3]int{a, b, c}
		}
	}

	result := GambleSlotResult{
		Reels:      reels,
		Outcome:    outcome,
		Won:        outcome == "win",
		Multiplier: multiplier,
	}

	if outcome == "win" || outcome == "bomb" {
		err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
			if err := s.repo.LockUserForQuota(txCtx, actor.UserID); err != nil {
				return err
			}
			quotas, err := s.repo.ListUserQuotas(txCtx, actor.UserID)
			if err != nil {
				return err
			}
			currentBase := s.cfg.DefaultQuotaBytes
			for _, q := range quotas {
				if q.ExpiresAt == nil {
					currentBase = q.Capacity
					break
				}
			}
			nextBase := int64(float64(currentBase) * multiplier)
			if nextBase < minGambleBaseQuotaBytes {
				nextBase = minGambleBaseQuotaBytes
			}
			if _, err := s.repo.UpsertBaseQuota(txCtx, actor.UserID, nextBase); err != nil {
				return err
			}
			summary, err := s.GetUserQuotaSummary(txCtx, actor.UserID)
			if err != nil {
				return err
			}
			result.PreviousCapacity = currentBase
			result.NewCapacity = nextBase
			result.Summary = summary
			return nil
		})
		if err != nil {
			return GambleSlotResult{}, err
		}
		return result, nil
	}

	summary, err := s.GetUserQuotaSummary(ctx, actor.UserID)
	if err != nil {
		return GambleSlotResult{}, err
	}
	result.Summary = summary
	return result, nil
}

func (s *Service) GambleRoulette(ctx context.Context, actor shared.Actor, numbers []int) (GambleRouletteResult, error) {
	if !actor.Authenticated {
		return GambleRouletteResult{}, shared.ErrUnauthorized
	}
	if len(numbers) != 5 {
		return GambleRouletteResult{}, &shared.ValidationError{Field: "numbers", Message: "must select exactly 5 numbers"}
	}
	chosen := make(map[int]struct{}, 5)
	for _, n := range numbers {
		if n < 1 || n > 36 {
			return GambleRouletteResult{}, &shared.ValidationError{Field: "numbers", Message: "numbers must be between 1 and 36"}
		}
		if _, dup := chosen[n]; dup {
			return GambleRouletteResult{}, &shared.ValidationError{Field: "numbers", Message: "numbers must be unique"}
		}
		chosen[n] = struct{}{}
	}

	hit := cryptoRandInt(3) == 0
	var ball int
	if hit {
		ball = numbers[cryptoRandInt(len(numbers))]
	} else {
		safe := make([]int, 0, 32)
		for n := 0; n <= 36; n++ {
			if _, isChosen := chosen[n]; !isChosen {
				safe = append(safe, n)
			}
		}
		ball = safe[cryptoRandInt(len(safe))]
	}

	if hit {
		err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
			if _, err := s.repo.SetUserDisabled(txCtx, actor.UserID, true); err != nil {
				return err
			}
			return s.repo.RevokeAllUserSessions(txCtx, actor.UserID)
		})
		if err != nil {
			return GambleRouletteResult{}, err
		}
		return GambleRouletteResult{Ball: ball, Hit: true, Banned: true}, nil
	}

	return GambleRouletteResult{Ball: ball, Hit: false, Banned: false}, nil
}

func (s *Service) GetUserQuotaSummary(ctx context.Context, userID int64) (application.QuotaSummary, error) {
	summary, err := s.repo.GetUserQuotaSummary(ctx, userID)
	if err != nil {
		return application.QuotaSummary{}, err
	}
	return application.QuotaSummary{
		TotalCapacity:  summary.TotalCapacity,
		UsedBytes:      summary.UsedBytes,
		ReservedBytes:  summary.ReservedBytes,
		AvailableBytes: summary.AvailableBytes,
	}, nil
}

func (s *Service) LockUserForQuota(ctx context.Context, userID int64) error {
	return s.repo.LockUserForQuota(ctx, userID)
}

func (s *Service) SearchUsers(ctx context.Context, actor shared.Actor, query string, limit int32) ([]identity.User, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	trimmed := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(query), "@"))
	if limit <= 0 {
		limit = 15
	}
	if limit > 25 {
		limit = 25
	}
	disabled := false
	filter := identity.ListUsersFilter{
		IsDisabled: &disabled,
		Page:       shared.Page{Limit: limit, Offset: 0},
	}
	if trimmed != "" {
		filter.Search = &trimmed
	}
	return s.repo.ListUsers(ctx, filter)
}

func (s *Service) AdminListUsers(ctx context.Context, actor shared.Actor, filter identity.ListUsersFilter) ([]identity.User, error) {
	if err := requireAdmin(actor); err != nil {
		return nil, err
	}
	if filter.SystemRole != nil && !filter.SystemRole.Valid() {
		return nil, &shared.ValidationError{Field: "system_role", Message: "invalid system role"}
	}
	return s.repo.ListUsers(ctx, filter)
}

func (s *Service) AdminUpdateUserRole(ctx context.Context, actor shared.Actor, targetUserID int64, role shared.SystemRole) (identity.User, error) {
	if err := requireAdmin(actor); err != nil {
		return identity.User{}, err
	}
	if !role.Valid() {
		return identity.User{}, &shared.ValidationError{Field: "system_role", Message: "invalid system role"}
	}
	if actor.UserID == targetUserID && role != shared.SystemRoleAdmin {
		return identity.User{}, &shared.ValidationError{Field: "system_role", Message: "cannot remove own admin role"}
	}

	var updated identity.User
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		u, err := s.repo.UpdateUserSystemRole(txCtx, targetUserID, role)
		if err != nil {
			return err
		}
		updated = u
		return s.recordEvent(txCtx, application.ActivityEvent{
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{targetUserID},
			Action:        "admin.user_role_updated",
			Details:       mustMarshalJSON(map[string]any{"target_user_id": targetUserID, "system_role": role}),
		})
	})
	if err != nil {
		return identity.User{}, err
	}
	return updated, nil
}

func (s *Service) AdminSetUserDisabled(ctx context.Context, actor shared.Actor, targetUserID int64, disabled bool) (identity.User, error) {
	if err := requireAdmin(actor); err != nil {
		return identity.User{}, err
	}
	if actor.UserID == targetUserID && disabled {
		return identity.User{}, &shared.ValidationError{Field: "is_disabled", Message: "cannot disable own account"}
	}

	var updated identity.User
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		u, err := s.repo.SetUserDisabled(txCtx, targetUserID, disabled)
		if err != nil {
			return err
		}
		if disabled {
			if err := s.repo.RevokeAllUserSessions(txCtx, targetUserID); err != nil {
				return err
			}
		}
		updated = u
		return s.recordEvent(txCtx, application.ActivityEvent{
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{targetUserID},
			Action:        "admin.user_status_updated",
			Details:       mustMarshalJSON(map[string]any{"target_user_id": targetUserID, "is_disabled": disabled}),
		})
	})
	if err != nil {
		return identity.User{}, err
	}
	return updated, nil
}

func (s *Service) AdminListUserQuotas(ctx context.Context, actor shared.Actor, targetUserID int64) (AdminUserQuotasResult, error) {
	if err := requireAdmin(actor); err != nil {
		return AdminUserQuotasResult{}, err
	}
	if _, err := s.repo.GetUserByID(ctx, targetUserID); err != nil {
		return AdminUserQuotasResult{}, err
	}
	summary, err := s.GetUserQuotaSummary(ctx, targetUserID)
	if err != nil {
		return AdminUserQuotasResult{}, err
	}
	quotas, err := s.repo.ListUserQuotas(ctx, targetUserID)
	if err != nil {
		return AdminUserQuotasResult{}, err
	}
	return AdminUserQuotasResult{
		Summary: summary,
		Quotas:  quotas,
	}, nil
}

func (s *Service) AdminSetBaseQuota(ctx context.Context, actor shared.Actor, targetUserID int64, capacity int64) (AdminQuotaUpdateResult, error) {
	if err := requireAdmin(actor); err != nil {
		return AdminQuotaUpdateResult{}, err
	}
	if capacity <= 0 {
		return AdminQuotaUpdateResult{}, &shared.ValidationError{Field: "capacity", Message: "must be positive"}
	}

	var result AdminQuotaUpdateResult
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.repo.LockUserForQuota(txCtx, targetUserID); err != nil {
			return err
		}
		quota, err := s.repo.UpsertBaseQuota(txCtx, targetUserID, capacity)
		if err != nil {
			return err
		}
		summary, err := s.GetUserQuotaSummary(txCtx, targetUserID)
		if err != nil {
			return err
		}
		overQuota := summary.TotalCapacity < summary.UsedBytes
		result = AdminQuotaUpdateResult{
			Quota:     quota,
			Summary:   summary,
			OverQuota: overQuota,
		}
		return s.recordEvent(txCtx, application.ActivityEvent{
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{targetUserID},
			Action:        "admin.quota_updated",
			Details: mustMarshalJSON(map[string]any{
				"target_user_id": targetUserID,
				"capacity":       capacity,
				"over_quota":     overQuota,
			}),
		})
	})
	if err != nil {
		return AdminQuotaUpdateResult{}, err
	}
	return result, nil
}

func (s *Service) AdminAddTemporaryQuota(ctx context.Context, actor shared.Actor, targetUserID int64, capacity int64, expiresAt time.Time) (identity.Quota, error) {
	if err := requireAdmin(actor); err != nil {
		return identity.Quota{}, err
	}
	if capacity <= 0 {
		return identity.Quota{}, &shared.ValidationError{Field: "capacity", Message: "must be positive"}
	}
	if !expiresAt.After(s.now()) {
		return identity.Quota{}, &shared.ValidationError{Field: "expires_at", Message: "must be in the future"}
	}
	if _, err := s.repo.GetUserByID(ctx, targetUserID); err != nil {
		return identity.Quota{}, err
	}

	var quota identity.Quota
	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		q, err := s.repo.AddTemporaryQuota(txCtx, targetUserID, capacity, expiresAt)
		if err != nil {
			return err
		}
		quota = q
		return s.recordEvent(txCtx, application.ActivityEvent{
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{targetUserID},
			Action:        "admin.temporary_quota_added",
			Details: mustMarshalJSON(map[string]any{
				"target_user_id": targetUserID,
				"quota_id":       q.ID,
				"capacity":       capacity,
				"expires_at":     expiresAt.UTC().Format(time.RFC3339),
			}),
		})
	})
	if err != nil {
		return identity.Quota{}, err
	}
	return quota, nil
}

func (s *Service) AdminDeleteQuota(ctx context.Context, actor shared.Actor, quotaID int64) error {
	if err := requireAdmin(actor); err != nil {
		return err
	}
	if quotaID <= 0 {
		return &shared.ValidationError{Field: "quota_id", Message: "must be positive"}
	}
	return s.repo.DeleteQuota(ctx, quotaID)
}

func requireAdmin(actor shared.Actor) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	if !actor.IsAdmin() {
		return shared.ErrForbidden
	}
	return nil
}

func (s *Service) recordAdminLogin(ctx context.Context, userID *int64, username string, ipAddress, userAgent *string, success bool, reason string) {
	_ = s.recordAdminLoginErr(ctx, userID, username, ipAddress, userAgent, success, reason)
}

func (s *Service) recordAdminLoginErr(ctx context.Context, userID *int64, username string, ipAddress, userAgent *string, success bool, reason string) error {
	payload := map[string]any{
		"username": username,
		"success":  success,
		"reason":   reason,
	}
	if ipAddress != nil {
		payload["ip_address"] = *ipAddress
	}
	if userAgent != nil {
		payload["user_agent"] = *userAgent
	}
	return s.recordEvent(ctx, application.ActivityEvent{
		UserID:  userID,
		Action:  "admin.login",
		Details: mustMarshalJSON(payload),
	})
}

func (s *Service) recordEvent(ctx context.Context, event application.ActivityEvent) error {
	if s.activity == nil {
		return nil
	}
	return s.activity.Record(ctx, event)
}

func mustMarshalJSON(v any) json.RawMessage {
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return data
}
