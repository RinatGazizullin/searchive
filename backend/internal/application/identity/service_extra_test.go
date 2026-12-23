package identity

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func strPtr(s string) *string { return &s }

func TestRegisterValidationAndConflict(t *testing.T) {
	repo := newFakeIdentityRepo()
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, nil, Config{})
	ctx := context.Background()

	if _, err := svc.Register(ctx, RegisterCommand{Username: strings.Repeat("a", 21), Password: "password123"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for >20-char username, got %v", err)
	}
	if _, err := svc.Register(ctx, RegisterCommand{Username: "alice", Password: "short"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for short password, got %v", err)
	}
	longName := strings.Repeat("n", 129)
	if _, err := svc.Register(ctx, RegisterCommand{Username: "alice", Password: "password123", FirstName: &longName}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for >128-char first_name, got %v", err)
	}
	if _, err := svc.Register(ctx, RegisterCommand{Username: "alice", Password: "password123", SecondName: &longName}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for >128-char second_name, got %v", err)
	}

	if _, err := svc.Register(ctx, RegisterCommand{Username: "alice", Password: "password123"}); err != nil {
		t.Fatalf("initial register failed: %v", err)
	}
	if _, err := svc.Register(ctx, RegisterCommand{Username: "ALICE", Password: "password123"}); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate username, got %v", err)
	}
}

func TestLoginRegularAndAdminAuditing(t *testing.T) {
	repo := newFakeIdentityRepo()
	rec := &fakeActivityRecorder{}
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, rec, Config{})
	ctx := context.Background()

	adminRole := shared.SystemRoleAdmin
	adminUser, _ := repo.CreateUser(ctx, identity.CreateUserInput{
		Username:     "boss",
		PasswordHash: "hashed:adminpass1",
		SystemRole:   &adminRole,
	})
	_, _ = svc.Register(ctx, RegisterCommand{Username: "member", Password: "memberpass1"})

	if _, err := svc.Login(ctx, LoginCommand{Username: "  ", Password: "x"}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for blank username, got %v", err)
	}
	if _, err := svc.Login(ctx, LoginCommand{Username: "ghost", Password: "password123"}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for unknown user, got %v", err)
	}
	if _, err := svc.Login(ctx, LoginCommand{Username: "member", Password: "wrong"}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for bad regular password, got %v", err)
	}
	if len(rec.events) != 0 {
		t.Fatalf("expected 0 admin audit events for regular user, got %d", len(rec.events))
	}

	ip := "127.0.0.1"
	ua := "TestAgent/1.0"
	if _, err := svc.Login(ctx, LoginCommand{Username: "boss", Password: "bad", IPAddress: &ip, UserAgent: &ua}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for bad admin password, got %v", err)
	}
	res, err := svc.Login(ctx, LoginCommand{Username: "boss", Password: "adminpass1", IPAddress: &ip, UserAgent: &ua})
	if err != nil || res.User.ID != adminUser.ID {
		t.Fatalf("expected admin login success, got res=%+v err=%v", res, err)
	}
	_, _ = repo.SetUserDisabled(ctx, adminUser.ID, true)
	if _, err := svc.Login(ctx, LoginCommand{Username: "boss", Password: "adminpass1", IPAddress: &ip}); !errors.Is(err, shared.ErrUserDisabled) {
		t.Fatalf("expected ErrUserDisabled for disabled admin, got %v", err)
	}

	if len(rec.events) != 3 {
		t.Fatalf("expected 3 admin.login events, got %d", len(rec.events))
	}
	expectedReasons := []string{"invalid_credentials", "ok", "user_disabled"}
	for i, want := range expectedReasons {
		var details map[string]any
		if err := json.Unmarshal(rec.events[i].Details, &details); err != nil {
			t.Fatalf("invalid json at event %d: %v", i, err)
		}
		if details["reason"] != want {
			t.Fatalf("event %d: expected reason %q, got %v", i, want, details["reason"])
		}
	}
}

func TestProfileSettingsNotificationsLogoutAndSessions(t *testing.T) {
	repo := newFakeIdentityRepo()
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, nil, Config{})
	ctx := context.Background()
	guest := shared.Actor{}

	if _, err := svc.GetMe(ctx, guest); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest GetMe, got %v", err)
	}
	if _, err := svc.UpdateProfile(ctx, guest, UpdateProfileCommand{}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest UpdateProfile, got %v", err)
	}
	if _, err := svc.GetSettings(ctx, guest); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest GetSettings, got %v", err)
	}
	dark := identity.ThemeDark
	if _, err := svc.UpdateSettings(ctx, guest, UpdateSettingsCommand{Theme: &dark}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest UpdateSettings, got %v", err)
	}
	if _, err := svc.MarkNotificationsRead(ctx, guest, nil); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest MarkNotificationsRead, got %v", err)
	}
	if err := svc.Logout(ctx, guest, ""); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest Logout, got %v", err)
	}

	reg, err := svc.Register(ctx, RegisterCommand{Username: "devuser", Password: "password123"})
	if err != nil {
		t.Fatalf("register failed: %v", err)
	}
	actor, err := svc.AuthenticateSession(ctx, reg.Token)
	if err != nil {
		t.Fatalf("authenticate failed: %v", err)
	}

	me, err := svc.GetMe(ctx, actor)
	if err != nil || me.Username != "devuser" {
		t.Fatalf("unexpected GetMe: %+v err=%v", me, err)
	}

	updated, err := svc.UpdateProfile(ctx, actor, UpdateProfileCommand{
		FirstName:  strPtr("  Ivan "),
		SecondName: strPtr("   "),
	})
	if err != nil {
		t.Fatalf("UpdateProfile failed: %v", err)
	}
	if updated.FirstName == nil || *updated.FirstName != "Ivan" || updated.SecondName != nil {
		t.Fatalf("unexpected normalized profile: first=%v second=%v", updated.FirstName, updated.SecondName)
	}

	if _, err := svc.UpdateSettings(ctx, actor, UpdateSettingsCommand{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty UpdateSettings, got %v", err)
	}
	badTheme := identity.Theme("neon")
	if _, err := svc.UpdateSettings(ctx, actor, UpdateSettingsCommand{Theme: &badTheme}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid theme, got %v", err)
	}
	badPalette := identity.Palette("rainbow")
	if _, err := svc.UpdateSettings(ctx, actor, UpdateSettingsCommand{Palette: &badPalette}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid palette, got %v", err)
	}
	emerald := identity.PaletteEmerald
	settings, err := svc.UpdateSettings(ctx, actor, UpdateSettingsCommand{Theme: &dark, Palette: &emerald})
	if err != nil || settings.Theme != identity.ThemeDark || settings.Palette != identity.PaletteEmerald {
		t.Fatalf("expected dark+emerald settings, got %+v err=%v", settings, err)
	}
	gotSettings, err := svc.GetSettings(ctx, actor)
	if err != nil || gotSettings.Theme != identity.ThemeDark || gotSettings.Palette != identity.PaletteEmerald {
		t.Fatalf("expected persisted dark+emerald settings, got %+v err=%v", gotSettings, err)
	}

	customTS := time.Date(2026, 12, 22, 1, 2, 3, 0, time.UTC)
	readAt, err := svc.MarkNotificationsRead(ctx, actor, &customTS)
	if err != nil || !readAt.Equal(customTS) {
		t.Fatalf("expected custom readAt %v, got %v err=%v", customTS, readAt, err)
	}

	if err := svc.RevokeSession(ctx, actor, 0); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for non-positive session id, got %v", err)
	}

	if err := svc.Logout(ctx, actor, reg.Token); err != nil {
		t.Fatalf("Logout failed: %v", err)
	}
	if _, err := svc.AuthenticateSession(ctx, reg.Token); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected session invalid after Logout, got %v", err)
	}
	if _, err := svc.AuthenticateSession(ctx, "   "); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for blank token, got %v", err)
	}
}

func TestQuotasSearchAndAdminManagement(t *testing.T) {
	repo := newFakeIdentityRepo()
	rec := &fakeActivityRecorder{}
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, rec, Config{})
	ctx := context.Background()

	adminRole := shared.SystemRoleAdmin
	adminUser, _ := repo.CreateUser(ctx, identity.CreateUserInput{
		Username:     "sysadmin",
		PasswordHash: "hashed:pass1234",
		SystemRole:   &adminRole,
	})
	u1, _ := svc.Register(ctx, RegisterCommand{Username: "alex", Password: "password123"})
	u2, _ := svc.Register(ctx, RegisterCommand{Username: "alena", Password: "password123"})
	_, _ = repo.SetUserDisabled(ctx, u2.User.ID, true)

	adminActor := shared.Actor{UserID: adminUser.ID, Username: adminUser.Username, SystemRole: shared.SystemRoleAdmin, Authenticated: true}
	userActor := shared.Actor{UserID: u1.User.ID, Username: u1.User.Username, SystemRole: shared.SystemRoleUser, Authenticated: true}

	found, err := svc.SearchUsers(ctx, userActor, "  @al ", 100)
	if err != nil || len(found) != 1 || found[0].Username != "alex" {
		t.Fatalf("expected only active 'alex' from SearchUsers, got %+v err=%v", found, err)
	}
	if _, err := svc.SearchUsers(ctx, shared.Actor{}, "al", 10); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest SearchUsers, got %v", err)
	}

	if _, err := svc.AdminAddTemporaryQuota(ctx, adminActor, u1.User.ID, 1024, time.Now().UTC().Add(-time.Hour)); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for past expires_at, got %v", err)
	}
	if _, err := svc.AdminAddTemporaryQuota(ctx, adminActor, u1.User.ID, 0, time.Now().UTC().Add(time.Hour)); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for non-positive capacity, got %v", err)
	}
	tempQ, err := svc.AdminAddTemporaryQuota(ctx, adminActor, u1.User.ID, 512*1024*1024, time.Now().UTC().Add(24*time.Hour))
	if err != nil {
		t.Fatalf("AdminAddTemporaryQuota failed: %v", err)
	}
	_, _ = repo.AddTemporaryQuota(ctx, u1.User.ID, 128*1024*1024, time.Now().UTC().Add(-2*time.Hour))

	myQuotas, err := svc.ListMyQuotas(ctx, userActor)
	if err != nil || len(myQuotas) != 2 {
		t.Fatalf("expected 2 active quotas (base + active temp), got %d err=%v", len(myQuotas), err)
	}
	mySummary, err := svc.GetMyQuota(ctx, userActor)
	if err != nil || mySummary.TotalCapacity != DefaultBaseQuotaBytes+512*1024*1024 {
		t.Fatalf("unexpected quota summary: %+v err=%v", mySummary, err)
	}

	adminQRes, err := svc.AdminListUserQuotas(ctx, adminActor, u1.User.ID)
	if err != nil || len(adminQRes.Quotas) != 3 {
		t.Fatalf("expected admin to see all 3 quota records, got %d err=%v", len(adminQRes.Quotas), err)
	}
	if err := svc.AdminDeleteQuota(ctx, adminActor, 0); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for quota_id=0, got %v", err)
	}
	if err := svc.AdminDeleteQuota(ctx, adminActor, tempQ.ID); err != nil {
		t.Fatalf("AdminDeleteQuota failed: %v", err)
	}

	if _, err := svc.AdminUpdateUserRole(ctx, adminActor, adminUser.ID, shared.SystemRoleUser); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation preventing admin self-demotion, got %v", err)
	}
	if _, err := svc.AdminSetUserDisabled(ctx, adminActor, adminUser.ID, true); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation preventing admin self-disable, got %v", err)
	}
	promoted, err := svc.AdminUpdateUserRole(ctx, adminActor, u1.User.ID, shared.SystemRoleModerator)
	if err != nil || promoted.SystemRole != shared.SystemRoleModerator {
		t.Fatalf("expected promotion to moderator, got %+v err=%v", promoted, err)
	}
	invalidRole := shared.SystemRole("superman")
	if _, err := svc.AdminListUsers(ctx, adminActor, identity.ListUsersFilter{SystemRole: &invalidRole}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid system_role filter, got %v", err)
	}
	listed, err := svc.AdminListUsers(ctx, adminActor, identity.ListUsersFilter{})
	if err != nil || len(listed) != 3 {
		t.Fatalf("expected 3 users in AdminListUsers, got %d err=%v", len(listed), err)
	}
}

func TestSecretQuotaAndRouletteValidationAndInvariants(t *testing.T) {
	repo := newFakeIdentityRepo()
	svc := NewService(repo, &fakeTxManager{}, fakeHasher{}, &fakeTokenGen{}, nil, Config{})
	ctx := context.Background()

	if _, err := svc.GambleSlot(ctx, shared.Actor{}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest GambleSlot, got %v", err)
	}
	if _, err := svc.GambleRoulette(ctx, shared.Actor{}, []int{1, 2, 3, 4, 5}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest GambleRoulette, got %v", err)
	}

	reg, _ := svc.Register(ctx, RegisterCommand{Username: "player", Password: "password123"})
	actor := shared.Actor{UserID: reg.User.ID, Username: "player", SystemRole: shared.SystemRoleUser, Authenticated: true}

	for _, tc := range [][]int{
		{1, 2, 3, 4},
		{1, 2, 3, 4, 5, 6},
		{0, 2, 3, 4, 5},
		{1, 2, 3, 4, 37},
		{1, 2, 3, 4, 4},
	} {
		if _, err := svc.GambleRoulette(ctx, actor, tc); !errors.Is(err, shared.ErrValidation) {
			t.Fatalf("expected ErrValidation for roulette numbers %v, got %v", tc, err)
		}
	}

	for i := 0; i < 40; i++ {
		res, err := svc.GambleSlot(ctx, actor)
		if err != nil {
			t.Fatalf("GambleSlot iteration %d failed: %v", i, err)
		}
		if res.Outcome != "win" && res.Outcome != "bomb" && res.Outcome != "miss" {
			t.Fatalf("unexpected outcome %q", res.Outcome)
		}
		for _, r := range res.Reels {
			if r < 0 || r > 6 {
				t.Fatalf("reel out of range: %v", res.Reels)
			}
		}
		if res.Summary.TotalCapacity < minGambleBaseQuotaBytes {
			t.Fatalf("quota dropped below 1 MiB floor: %d", res.Summary.TotalCapacity)
		}
	}

	sawHit, sawMiss := false, false
	chosen := []int{3, 7, 14, 21, 35}
	for i := 0; i < 60 && (!sawHit || !sawMiss); i++ {
		u, _ := svc.Register(ctx, RegisterCommand{Username: "p" + strings.Repeat("x", 1) + string(rune('a'+(i%26))) + string(rune('0'+(i/26))), Password: "password123"})
		a := shared.Actor{UserID: u.User.ID, Username: u.User.Username, SystemRole: shared.SystemRoleUser, Authenticated: true}
		res, err := svc.GambleRoulette(ctx, a, chosen)
		if err != nil {
			t.Fatalf("GambleRoulette failed: %v", err)
		}
		if res.Ball < 0 || res.Ball > 36 {
			t.Fatalf("ball out of range 0..36: %d", res.Ball)
		}
		if res.Hit {
			sawHit = true
			if !res.Banned {
				t.Fatal("expected Banned=true on roulette hit")
			}
			if _, err := svc.AuthenticateSession(ctx, u.Token); !errors.Is(err, shared.ErrUnauthorized) {
				t.Fatalf("expected session revoked on hit, got %v", err)
			}
		} else {
			sawMiss = true
			if res.Banned {
				t.Fatal("expected Banned=false on roulette miss")
			}
			for _, n := range chosen {
				if res.Ball == n {
					t.Fatalf("ball %d matched chosen number on miss", res.Ball)
				}
			}
			if _, err := svc.AuthenticateSession(ctx, u.Token); err != nil {
				t.Fatalf("expected session still active on miss, got %v", err)
			}
		}
	}
	if !sawHit || !sawMiss {
		t.Fatalf("expected both hit and miss outcomes over 60 trials (sawHit=%v, sawMiss=%v)", sawHit, sawMiss)
	}
}
