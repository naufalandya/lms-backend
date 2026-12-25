package model

import (
	"database/sql"
	"time"
)

// =============================================================================
// USER & AUTH — DB MODELS
// =============================================================================

type UserLevel struct {
	LevelNumber int      `db:"level_number" json:"level_number"`
	Name        string   `db:"name"         json:"name"`
	XPRequired  int64    `db:"xp_required"  json:"xp_required"`
	BadgeURL    *string  `db:"badge_url"    json:"badge_url"`
	Perks       []string `db:"-"            json:"perks"` // scanned from JSONB separately
}

// ─── User ────────────────────────────────────────────────────────────────────

type User struct {
	ID                string          `db:"id"                   json:"id"`
	Name              string          `db:"name"                 json:"name"`
	Email             string          `db:"email"                json:"email"`
	Phone             *string         `db:"phone"                json:"phone"`
	PasswordHash      *string         `db:"password_hash"        json:"-"`
	AvatarURL         *string         `db:"avatar_url"           json:"avatar_url"`
	Bio               *string         `db:"bio"                  json:"bio"`
	Role              UserRole        `db:"role"                 json:"role"`
	Level             int             `db:"level"                json:"level"`
	XP                int64           `db:"xp"                   json:"xp"`
	IsActive          bool            `db:"is_active"            json:"is_active"`
	IsBanned          bool            `db:"is_banned"            json:"is_banned"`
	BanReason         *string         `db:"ban_reason"           json:"ban_reason"`
	BannedUntil       *time.Time      `db:"banned_until"         json:"banned_until"`
	EmailVerified     bool            `db:"email_verified"       json:"email_verified"`
	EmailVerifiedAt   *time.Time      `db:"email_verified_at"    json:"email_verified_at"`
	LastLoginAt       *time.Time      `db:"last_login_at"        json:"last_login_at"`
	StreakDays        int             `db:"streak_days"          json:"streak_days"`
	LongestStreakDays int             `db:"longest_streak_days"  json:"longest_streak_days"`
	LastStreakDate    *string         `db:"last_streak_date"     json:"last_streak_date"` // DATE as string
	OAuthProvider     *string         `db:"oauth_provider"       json:"oauth_provider"`
	OAuthProviderID   *string         `db:"oauth_provider_id"    json:"-"`
	ReferralCode      *string         `db:"referral_code"        json:"referral_code"`
	ReferredByID      *string         `db:"referred_by_id"       json:"referred_by_id"`
	Preferences       UserPreferences `db:"-"                    json:"preferences"` // scanned separately
	CreatedAt         time.Time       `db:"created_at"           json:"created_at"`
	UpdatedAt         time.Time       `db:"updated_at"           json:"updated_at"`
	DeletedAt         *time.Time      `db:"deleted_at"           json:"deleted_at,omitempty"`
}

// UserWithRaw is used for scanning rows that include raw JSONB
type UserWithRaw struct {
	User
	PreferencesRaw []byte `db:"preferences"`
}

// ─── Email Verification Token ─────────────────────────────────────────────────

type EmailVerificationToken struct {
	ID        string     `db:"id"         json:"id"`
	UserID    string     `db:"user_id"    json:"user_id"`
	TokenHash string     `db:"token_hash" json:"-"`
	ExpiresAt time.Time  `db:"expires_at" json:"expires_at"`
	UsedAt    *time.Time `db:"used_at"    json:"used_at"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

// ─── Password Reset Token ─────────────────────────────────────────────────────

type PasswordResetToken struct {
	ID        string     `db:"id"         json:"id"`
	UserID    string     `db:"user_id"    json:"user_id"`
	TokenHash string     `db:"token_hash" json:"-"`
	ExpiresAt time.Time  `db:"expires_at" json:"expires_at"`
	UsedAt    *time.Time `db:"used_at"    json:"used_at"`
	IP        *string    `db:"ip"         json:"ip"`
	CreatedAt time.Time  `db:"created_at" json:"created_at"`
}

// ─── User Session ─────────────────────────────────────────────────────────────

type UserSession struct {
	ID               string     `db:"id"                  json:"id"`
	UserID           string     `db:"user_id"             json:"user_id"`
	RefreshTokenHash string     `db:"refresh_token_hash"  json:"-"`
	DeviceID         *string    `db:"device_id"           json:"device_id"`
	Platform         *Platform  `db:"platform"            json:"platform"`
	UserAgent        *string    `db:"user_agent"          json:"user_agent"`
	IP               *string    `db:"ip"                  json:"ip"`
	LocationCountry  *string    `db:"location_country"    json:"location_country"`
	LocationCity     *string    `db:"location_city"       json:"location_city"`
	LastActiveAt     time.Time  `db:"last_active_at"      json:"last_active_at"`
	ExpiresAt        time.Time  `db:"expires_at"          json:"expires_at"`
	RevokedAt        *time.Time `db:"revoked_at"          json:"revoked_at"`
	CreatedAt        time.Time  `db:"created_at"          json:"created_at"`
}

// ─── Push Token ───────────────────────────────────────────────────────────────

type PushToken struct {
	ID        string    `db:"id"         json:"id"`
	UserID    string    `db:"user_id"    json:"user_id"`
	Token     string    `db:"token"      json:"-"`
	Platform  Platform  `db:"platform"   json:"platform"`
	DeviceID  *string   `db:"device_id"  json:"device_id"`
	IsActive  bool      `db:"is_active"  json:"is_active"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ─── User Activity Log ────────────────────────────────────────────────────────

type UserActivityLog struct {
	ID        int64        `db:"id"         json:"id"`
	UserID    string       `db:"user_id"    json:"user_id"`
	Action    string       `db:"action"     json:"action"`
	Metadata  sql.RawBytes `db:"metadata"   json:"-"` // JSONB raw
	IP        *string      `db:"ip"         json:"ip"`
	CreatedAt time.Time    `db:"created_at" json:"created_at"`
}

type UserActivityLogMeta map[string]interface{}
