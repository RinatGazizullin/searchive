package identity

import (
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type Theme string

const (
	ThemeSystem Theme = "system"
	ThemeLight  Theme = "light"
	ThemeDark   Theme = "dark"
)

func (t Theme) Valid() bool {
	switch t {
	case ThemeSystem, ThemeLight, ThemeDark:
		return true
	default:
		return false
	}
}

type Palette string

const (
	PaletteSapphire   Palette = "sapphire"
	PaletteIndigo     Palette = "indigo"
	PaletteAmethyst   Palette = "amethyst"
	PaletteTeal       Palette = "teal"
	PaletteEmerald    Palette = "emerald"
	PaletteTerracotta Palette = "terracotta"
	PaletteGraphite   Palette = "graphite"
)

func (p Palette) Valid() bool {
	switch p {
	case PaletteSapphire,
		PaletteIndigo,
		PaletteAmethyst,
		PaletteTeal,
		PaletteEmerald,
		PaletteTerracotta,
		PaletteGraphite:
		return true
	default:
		return false
	}
}

type User struct {
	ID                  int64
	Username            string
	PasswordHash        string
	CreatedAt           time.Time
	FirstName           *string
	SecondName          *string
	SystemRole          shared.SystemRole
	IsDisabled          bool
	SettingsID          *int64
	NotificationsReadAt time.Time
}

type Settings struct {
	ID        int64
	Theme     Theme
	Palette   Palette
	CreatedAt time.Time
}

type Session struct {
	ID         int64
	UserID     int64
	TokenHash  string
	UserAgent  *string
	IPAddress  *string
	CreatedAt  time.Time
	LastUsedAt time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
}

type ActiveSession struct {
	Session
	Username            string
	SystemRole          shared.SystemRole
	IsDisabled          bool
	NotificationsReadAt time.Time
}

type Quota struct {
	ID        int64
	UserID    int64
	Capacity  int64
	ExpiresAt *time.Time
}

type QuotaSummary struct {
	TotalCapacity  int64
	UsedBytes      int64
	ReservedBytes  int64
	AvailableBytes int64
}

type CreateUserInput struct {
	Username     string
	PasswordHash string
	FirstName    *string
	SecondName   *string
	SystemRole   *shared.SystemRole
}

type CreateSessionInput struct {
	UserID    int64
	TokenHash string
	UserAgent *string
	IPAddress *string
	ExpiresAt time.Time
}

type ListUsersFilter struct {
	SystemRole *shared.SystemRole
	IsDisabled *bool
	Search     *string
	Page       shared.Page
}
