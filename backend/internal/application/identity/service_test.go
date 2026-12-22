package identity

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type fakeTxManager struct {
	calls int
}

func (f *fakeTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

type fakeHasher struct{}

func (fakeHasher) Hash(password string) (string, error) {
	return "hashed:" + password, nil
}

func (fakeHasher) Verify(hash, password string) bool {
	return hash == "hashed:"+password
}

type fakeTokenGen struct {
	seq int
}

func (g *fakeTokenGen) GenerateSessionToken() (string, error) {
	g.seq++
	return "raw-token-" + string(rune('0'+g.seq)), nil
}

func (g *fakeTokenGen) HashToken(token string) string {
	return "sha256:" + token
}

type fakeActivityRecorder struct {
	events []application.ActivityEvent
}

func (r *fakeActivityRecorder) Record(_ context.Context, event application.ActivityEvent) error {
	r.events = append(r.events, event)
	return nil
}

type fakeIdentityRepo struct {
	nextUserID    int64
	nextSessionID int64
	nextQuotaID   int64
	users         map[int64]identity.User
	settings      map[int64]identity.Settings
	sessions      map[int64]identity.Session
	quotas        map[int64]identity.Quota
	usedBytes     map[int64]int64
	reservedBytes map[int64]int64
	lockedUsers   []int64
}

func newFakeIdentityRepo() *fakeIdentityRepo {
	return &fakeIdentityRepo{
		nextUserID:    1,
		nextSessionID: 1,
		nextQuotaID:   1,
		users:         make(map[int64]identity.User),
		settings:      make(map[int64]identity.Settings),
		sessions:      make(map[int64]identity.Session),
		quotas:        make(map[int64]identity.Quota),
		usedBytes:     make(map[int64]int64),
		reservedBytes: make(map[int64]int64),
	}
}

func (r *fakeIdentityRepo) CreateUser(_ context.Context, input identity.CreateUserInput) (identity.User, error) {
	for _, u := range r.users {
		if strings.EqualFold(u.Username, input.Username) {
			return identity.User{}, shared.ErrConflict
		}
	}
	id := r.nextUserID
	r.nextUserID++
	role := shared.SystemRoleUser
	if input.SystemRole != nil {
		role = *input.SystemRole
	}
	now := time.Now().UTC()
	settingsID := id
	r.settings[id] = identity.Settings{ID: settingsID, Theme: identity.ThemeSystem, Palette: identity.PaletteSapphire, CreatedAt: now}
	u := identity.User{
		ID:                  id,
		Username:            input.Username,
		PasswordHash:        input.PasswordHash,
		CreatedAt:           now,
		FirstName:           input.FirstName,
		SecondName:          input.SecondName,
		SystemRole:          role,
		SettingsID:          &settingsID,
		NotificationsReadAt: now,
	}
	r.users[id] = u
	return u, nil
}

func (r *fakeIdentityRepo) GetUserByID(_ context.Context, id int64) (identity.User, error) {
	u, ok := r.users[id]
	if !ok {
		return identity.User{}, shared.ErrNotFound
	}
	return u, nil
}

func (r *fakeIdentityRepo) GetUserByUsername(_ context.Context, username string) (identity.User, error) {
	for _, u := range r.users {
		if strings.EqualFold(u.Username, username) {
			return u, nil
		}
	}
	return identity.User{}, shared.ErrNotFound
}

func (r *fakeIdentityRepo) ListUsers(_ context.Context, filter identity.ListUsersFilter) ([]identity.User, error) {
	out := make([]identity.User, 0)
	for _, u := range r.users {
		if filter.SystemRole != nil && u.SystemRole != *filter.SystemRole {
			continue
		}
		if filter.IsDisabled != nil && u.IsDisabled != *filter.IsDisabled {
			continue
		}
		if filter.Search != nil && !strings.Contains(strings.ToLower(u.Username), strings.ToLower(*filter.Search)) {
			continue
		}
		out = append(out, u)
	}
	return out, nil
}

func (r *fakeIdentityRepo) UpdateUserProfile(_ context.Context, userID int64, firstName, secondName *string) (identity.User, error) {
	u, ok := r.users[userID]
	if !ok {
		return identity.User{}, shared.ErrNotFound
	}
	u.FirstName = firstName
	u.SecondName = secondName
	r.users[userID] = u
	return u, nil
}

func (r *fakeIdentityRepo) UpdateUserPassword(_ context.Context, userID int64, passwordHash string) error {
	u, ok := r.users[userID]
	if !ok {
		return shared.ErrNotFound
	}
	u.PasswordHash = passwordHash
	r.users[userID] = u
	return nil
}

func (r *fakeIdentityRepo) UpdateUserSystemRole(_ context.Context, userID int64, role shared.SystemRole) (identity.User, error) {
	u, ok := r.users[userID]
	if !ok {
		return identity.User{}, shared.ErrNotFound
	}
	u.SystemRole = role
	r.users[userID] = u
	return u, nil
}

func (r *fakeIdentityRepo) SetUserDisabled(_ context.Context, userID int64, disabled bool) (identity.User, error) {
	u, ok := r.users[userID]
	if !ok {
		return identity.User{}, shared.ErrNotFound
	}
	u.IsDisabled = disabled
	r.users[userID] = u
	return u, nil
}

func (r *fakeIdentityRepo) MarkNotificationsRead(_ context.Context, userID int64, readAt *time.Time) (time.Time, error) {
	u, ok := r.users[userID]
	if !ok {
		return time.Time{}, shared.ErrNotFound
	}
	ts := time.Now().UTC()
	if readAt != nil {
		ts = *readAt
	}
	u.NotificationsReadAt = ts
	r.users[userID] = u
	return ts, nil
}

func (r *fakeIdentityRepo) GetUserSettings(_ context.Context, userID int64) (identity.Settings, error) {
	s, ok := r.settings[userID]
	if !ok {
		return identity.Settings{}, shared.ErrNotFound
	}
	return s, nil
}

func (r *fakeIdentityRepo) UpdateUserSettings(_ context.Context, userID int64, theme *identity.Theme, palette *identity.Palette) (identity.Settings, error) {
	s, ok := r.settings[userID]
	if !ok {
		return identity.Settings{}, shared.ErrNotFound
	}
	if theme != nil {
		s.Theme = *theme
	}
	if palette != nil {
		s.Palette = *palette
	}
	r.settings[userID] = s
	return s, nil
}

func (r *fakeIdentityRepo) CreateUserSession(_ context.Context, input identity.CreateSessionInput) (identity.Session, error) {
	id := r.nextSessionID
	r.nextSessionID++
	now := time.Now().UTC()
	sess := identity.Session{
		ID:         id,
		UserID:     input.UserID,
		TokenHash:  input.TokenHash,
		UserAgent:  input.UserAgent,
		IPAddress:  input.IPAddress,
		CreatedAt:  now,
		LastUsedAt: now,
		ExpiresAt:  input.ExpiresAt,
	}
	r.sessions[id] = sess
	return sess, nil
}

func (r *fakeIdentityRepo) GetActiveSessionByTokenHash(_ context.Context, tokenHash string) (identity.ActiveSession, error) {
	now := time.Now().UTC()
	for _, sess := range r.sessions {
		if sess.TokenHash != tokenHash || sess.RevokedAt != nil || !sess.ExpiresAt.After(now) {
			continue
		}
		u := r.users[sess.UserID]
		if u.IsDisabled {
			return identity.ActiveSession{}, shared.ErrNotFound
		}
		return identity.ActiveSession{
			Session:             sess,
			Username:            u.Username,
			SystemRole:          u.SystemRole,
			IsDisabled:          u.IsDisabled,
			NotificationsReadAt: u.NotificationsReadAt,
		}, nil
	}
	return identity.ActiveSession{}, shared.ErrNotFound
}

func (r *fakeIdentityRepo) ListActiveUserSessions(_ context.Context, userID int64) ([]identity.Session, error) {
	now := time.Now().UTC()
	out := make([]identity.Session, 0)
	for _, sess := range r.sessions {
		if sess.UserID == userID && sess.RevokedAt == nil && sess.ExpiresAt.After(now) {
			out = append(out, sess)
		}
	}
	return out, nil
}

func (r *fakeIdentityRepo) TouchUserSession(_ context.Context, sessionID int64) error {
	sess, ok := r.sessions[sessionID]
	if ok && sess.RevokedAt == nil {
		sess.LastUsedAt = time.Now().UTC()
		r.sessions[sessionID] = sess
	}
	return nil
}

func (r *fakeIdentityRepo) RevokeUserSession(_ context.Context, sessionID int64) error {
	sess, ok := r.sessions[sessionID]
	if ok && sess.RevokedAt == nil {
		now := time.Now().UTC()
		sess.RevokedAt = &now
		r.sessions[sessionID] = sess
	}
	return nil
}

func (r *fakeIdentityRepo) RevokeUserSessionByTokenHash(_ context.Context, tokenHash string) error {
	now := time.Now().UTC()
	for id, sess := range r.sessions {
		if sess.TokenHash == tokenHash && sess.RevokedAt == nil {
			sess.RevokedAt = &now
			r.sessions[id] = sess
		}
	}
	return nil
}

func (r *fakeIdentityRepo) RevokeAllUserSessions(_ context.Context, userID int64) error {
	now := time.Now().UTC()
	for id, sess := range r.sessions {
		if sess.UserID == userID && sess.RevokedAt == nil {
			sess.RevokedAt = &now
			r.sessions[id] = sess
		}
	}
	return nil
}

func (r *fakeIdentityRepo) UpsertBaseQuota(_ context.Context, userID int64, capacity int64) (identity.Quota, error) {
	for id, q := range r.quotas {
		if q.UserID == userID && q.ExpiresAt == nil {
			q.Capacity = capacity
			r.quotas[id] = q
			return q, nil
		}
	}
	id := r.nextQuotaID
	r.nextQuotaID++
	q := identity.Quota{ID: id, UserID: userID, Capacity: capacity}
	r.quotas[id] = q
	return q, nil
}

func (r *fakeIdentityRepo) AddTemporaryQuota(_ context.Context, userID int64, capacity int64, expiresAt time.Time) (identity.Quota, error) {
	id := r.nextQuotaID
	r.nextQuotaID++
	exp := expiresAt
	q := identity.Quota{ID: id, UserID: userID, Capacity: capacity, ExpiresAt: &exp}
	r.quotas[id] = q
	return q, nil
}

func (r *fakeIdentityRepo) DeleteQuota(_ context.Context, quotaID int64) error {
	delete(r.quotas, quotaID)
	return nil
}

func (r *fakeIdentityRepo) ListUserQuotas(_ context.Context, userID int64) ([]identity.Quota, error) {
	out := make([]identity.Quota, 0)
	for _, q := range r.quotas {
		if q.UserID == userID {
			out = append(out, q)
		}
	}
	return out, nil
}

func (r *fakeIdentityRepo) GetUserQuotaSummary(_ context.Context, userID int64) (identity.QuotaSummary, error) {
	now := time.Now().UTC()
	var total int64
	for _, q := range r.quotas {
		if q.UserID == userID && (q.ExpiresAt == nil || q.ExpiresAt.After(now)) {
			total += q.Capacity
		}
	}
	used := r.usedBytes[userID]
	reserved := r.reservedBytes[userID]
	avail := total - used - reserved
	if avail < 0 {
		avail = 0
	}
	return identity.QuotaSummary{
		TotalCapacity:  total,
		UsedBytes:      used,
		ReservedBytes:  reserved,
		AvailableBytes: avail,
	}, nil
}

func (r *fakeIdentityRepo) LockUserForQuota(_ context.Context, userID int64) error {
	if _, ok := r.users[userID]; !ok {
		return shared.ErrNotFound
	}
	r.lockedUsers = append(r.lockedUsers, userID)
	return nil
}

func TestRegisterCreatesUserDefaultQuotaAndSession(t *testing.T) {
	repo := newFakeIdentityRepo()
	tx := &fakeTxManager{}
	svc := NewService(repo, tx, fakeHasher{}, &fakeTokenGen{}, &fakeActivityRecorder{}, Config{})

	res, err := svc.Register(context.Background(), RegisterCommand{
		Username: "alice",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("unexpected register error: %v", err)
	}
	if res.User.Username != "alice" || res.User.SystemRole != shared.SystemRoleUser {
		t.Fatalf("unexpected user: %+v", res.User)
	}
	if res.Token == "" {
		t.Fatal("expected session token")
	}
	if tx.calls != 1 {
		t.Fatalf("expected 1 transaction, got %d", tx.calls)
	}

	summary, err := svc.GetUserQuotaSummary(context.Background(), res.User.ID)
	if err != nil {
		t.Fatalf("unexpected quota error: %v", err)
	}
	if summary.TotalCapacity != DefaultBaseQuotaBytes {
		t.Fatalf("expected default quota %d, got %d", DefaultBaseQuotaBytes, summary.TotalCapacity)
	}

	actor, err := svc.AuthenticateSession(context.Background(), res.Token)
	if err != nil {
		t.Fatalf("expected valid session: %v", err)
	}
	if actor.UserID != res.User.ID || !actor.Authenticated {
		t.Fatalf("unexpected actor: %+v", actor)
	}
}

func TestChangePasswordRevokesAllSessions(t *testing.T) {
	repo := newFakeIdentityRepo()
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, nil, Config{})

	reg, err := svc.Register(context.Background(), RegisterCommand{
		Username: "bob",
		Password: "old-password1",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	login2, err := svc.Login(context.Background(), LoginCommand{
		Username: "bob",
		Password: "old-password1",
	})
	if err != nil {
		t.Fatalf("second login failed: %v", err)
	}

	actor := shared.Actor{UserID: reg.User.ID, Username: reg.User.Username, SystemRole: shared.SystemRoleUser, Authenticated: true}

	if err := svc.ChangePassword(context.Background(), actor, ChangePasswordCommand{
		CurrentPassword: "wrong-password",
		NewPassword:     "new-password1",
	}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for wrong current password, got %v", err)
	}

	if err := svc.ChangePassword(context.Background(), actor, ChangePasswordCommand{
		CurrentPassword: "old-password1",
		NewPassword:     "new-password1",
	}); err != nil {
		t.Fatalf("change password failed: %v", err)
	}

	if _, err := svc.AuthenticateSession(context.Background(), reg.Token); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected first session revoked, got %v", err)
	}
	if _, err := svc.AuthenticateSession(context.Background(), login2.Token); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected second session revoked, got %v", err)
	}
	if _, err := svc.Login(context.Background(), LoginCommand{Username: "bob", Password: "new-password1"}); err != nil {
		t.Fatalf("expected login with new password to succeed: %v", err)
	}
}

func TestAdminLoginAuditsSuccessAndFailures(t *testing.T) {
	repo := newFakeIdentityRepo()
	rec := &fakeActivityRecorder{}
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, rec, Config{})

	adminRole := shared.SystemRoleAdmin
	adminUser, _ := repo.CreateUser(context.Background(), identity.CreateUserInput{
		Username:     "rootadmin",
		PasswordHash: "hashed:secret123",
		SystemRole:   &adminRole,
	})
	regularRole := shared.SystemRoleUser
	_, _ = repo.CreateUser(context.Background(), identity.CreateUserInput{
		Username:     "regular",
		PasswordHash: "hashed:secret123",
		SystemRole:   &regularRole,
	})

	ip := "10.0.0.1"
	if _, err := svc.AdminLogin(context.Background(), LoginCommand{
		Username:  "regular",
		Password:  "secret123",
		IPAddress: &ip,
	}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-admin, got %v", err)
	}

	if _, err := svc.AdminLogin(context.Background(), LoginCommand{
		Username:  "rootadmin",
		Password:  "wrongpass",
		IPAddress: &ip,
	}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for bad password, got %v", err)
	}

	res, err := svc.AdminLogin(context.Background(), LoginCommand{
		Username:  "rootadmin",
		Password:  "secret123",
		IPAddress: &ip,
	})
	if err != nil {
		t.Fatalf("expected admin login success, got %v", err)
	}
	if res.User.ID != adminUser.ID {
		t.Fatalf("unexpected admin user id %d", res.User.ID)
	}

	if len(rec.events) != 3 {
		t.Fatalf("expected 3 admin.login audit events, got %d", len(rec.events))
	}
	for i, ev := range rec.events {
		if ev.Action != "admin.login" {
			t.Fatalf("event %d: expected action admin.login, got %q", i, ev.Action)
		}
		var details map[string]any
		if err := json.Unmarshal(ev.Details, &details); err != nil {
			t.Fatalf("event %d: invalid details JSON: %v", i, err)
		}
		if details["ip_address"] != "10.0.0.1" {
			t.Fatalf("event %d: expected ip_address 10.0.0.1, got %v", i, details["ip_address"])
		}
	}
}

func TestAdminSetBaseQuotaReportsOverQuotaAndDisableRevokesSessions(t *testing.T) {
	repo := newFakeIdentityRepo()
	rec := &fakeActivityRecorder{}
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, rec, Config{})

	reg, err := svc.Register(context.Background(), RegisterCommand{
		Username: "carol",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	repo.usedBytes[reg.User.ID] = 500 * 1024 * 1024

	adminActor := shared.Actor{UserID: 99, Username: "admin", SystemRole: shared.SystemRoleAdmin, Authenticated: true}
	userActor := shared.Actor{UserID: reg.User.ID, Username: "carol", SystemRole: shared.SystemRoleUser, Authenticated: true}

	if _, err := svc.AdminSetBaseQuota(context.Background(), userActor, reg.User.ID, 100*1024*1024); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for non-admin, got %v", err)
	}

	quotaRes, err := svc.AdminSetBaseQuota(context.Background(), adminActor, reg.User.ID, 100*1024*1024)
	if err != nil {
		t.Fatalf("unexpected quota update error: %v", err)
	}
	if !quotaRes.OverQuota {
		t.Fatal("expected over_quota=true when new base quota < used_bytes")
	}
	if quotaRes.Summary.AvailableBytes != 0 {
		t.Fatalf("expected 0 available bytes, got %d", quotaRes.Summary.AvailableBytes)
	}

	disabledUser, err := svc.AdminSetUserDisabled(context.Background(), adminActor, reg.User.ID, true)
	if err != nil {
		t.Fatalf("disable user failed: %v", err)
	}
	if !disabledUser.IsDisabled {
		t.Fatal("expected user to be disabled")
	}
	if _, err := svc.AuthenticateSession(context.Background(), reg.Token); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected session revoked on user disable, got %v", err)
	}
	if _, err := svc.Login(context.Background(), LoginCommand{Username: "carol", Password: "password123"}); !errors.Is(err, shared.ErrUserDisabled) {
		t.Fatalf("expected ErrUserDisabled on login, got %v", err)
	}
}

func TestRevokeSessionEnforcesOwnership(t *testing.T) {
	repo := newFakeIdentityRepo()
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, nil, Config{})

	u1, _ := svc.Register(context.Background(), RegisterCommand{Username: "u1", Password: "password123"})
	u2, _ := svc.Register(context.Background(), RegisterCommand{Username: "u2", Password: "password123"})

	u1Actor := shared.Actor{UserID: u1.User.ID, Username: "u1", SystemRole: shared.SystemRoleUser, Authenticated: true}
	u2Actor := shared.Actor{UserID: u2.User.ID, Username: "u2", SystemRole: shared.SystemRoleUser, Authenticated: true}

	u2Sessions, err := svc.ListSessions(context.Background(), u2Actor)
	if err != nil || len(u2Sessions) != 1 {
		t.Fatalf("expected 1 session for u2, got %d err=%v", len(u2Sessions), err)
	}

	if err := svc.RevokeSession(context.Background(), u1Actor, u2Sessions[0].ID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound revoking another user's session, got %v", err)
	}
	if err := svc.RevokeSession(context.Background(), u2Actor, u2Sessions[0].ID); err != nil {
		t.Fatalf("expected revoking own session to succeed: %v", err)
	}
}
