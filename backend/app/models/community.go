package model

import "time"

// =============================================================================
// COMMUNITY — DB MODELS
// =============================================================================

// ─── Comment ─────────────────────────────────────────────────────────────────

type Comment struct {
	ID                   string     `db:"id"                     json:"id"`
	TopicID              string     `db:"topic_id"               json:"topic_id"`
	UserID               string     `db:"user_id"                json:"user_id"`
	ParentID             *string    `db:"parent_id"              json:"parent_id"`
	Content              string     `db:"content"                json:"content"`
	TimestampSeconds     *int       `db:"timestamp_seconds"      json:"timestamp_seconds"`
	IsPinned             bool       `db:"is_pinned"              json:"is_pinned"`
	IsInstructorResponse bool       `db:"is_instructor_response" json:"is_instructor_response"`
	IsDeleted            bool       `db:"is_deleted"             json:"is_deleted"`
	DeletedAt            *time.Time `db:"deleted_at"             json:"deleted_at,omitempty"`
	DeletedBy            *string    `db:"deleted_by"             json:"deleted_by,omitempty"`
	LikeCount            int        `db:"like_count"             json:"like_count"`
	ReplyCount           int        `db:"reply_count"            json:"reply_count"`
	MentionUserIDs       []string   `db:"mention_user_ids"       json:"mention_user_ids"`
	CreatedAt            time.Time  `db:"created_at"             json:"created_at"`
	UpdatedAt            time.Time  `db:"updated_at"             json:"updated_at"`
}

// ─── Like ─────────────────────────────────────────────────────────────────────

type Like struct {
	ID           string       `db:"id"            json:"id"`
	UserID       string       `db:"user_id"       json:"user_id"`
	ResourceType ResourceType `db:"resource_type" json:"resource_type"`
	ResourceID   string       `db:"resource_id"   json:"resource_id"`
	CreatedAt    time.Time    `db:"created_at"    json:"created_at"`
}

// ─── Bookmark ─────────────────────────────────────────────────────────────────

type Bookmark struct {
	ID           string       `db:"id"            json:"id"`
	UserID       string       `db:"user_id"       json:"user_id"`
	ResourceType ResourceType `db:"resource_type" json:"resource_type"`
	ResourceID   string       `db:"resource_id"   json:"resource_id"`
	Note         *string      `db:"note"          json:"note"`
	CreatedAt    time.Time    `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time    `db:"updated_at"    json:"updated_at"`
}

// ─── Review ───────────────────────────────────────────────────────────────────

type Review struct {
	ID                   string     `db:"id"                      json:"id"`
	CourseID             string     `db:"course_id"               json:"course_id"`
	UserID               string     `db:"user_id"                 json:"user_id"`
	Rating               int        `db:"rating"                  json:"rating"`
	Title                *string    `db:"title"                   json:"title"`
	Body                 *string    `db:"body"                    json:"body"`
	Pros                 []string   `db:"pros"                    json:"pros"`
	Cons                 []string   `db:"cons"                    json:"cons"`
	HelpfulCount         int        `db:"helpful_count"           json:"helpful_count"`
	IsVerifiedPurchase   bool       `db:"is_verified_purchase"    json:"is_verified_purchase"`
	IsFeatured           bool       `db:"is_featured"             json:"is_featured"`
	IsDeleted            bool       `db:"is_deleted"              json:"is_deleted"`
	DeletedAt            *time.Time `db:"deleted_at"              json:"deleted_at,omitempty"`
	InstructorResponse   *string    `db:"instructor_response"     json:"instructor_response"`
	InstructorResponseAt *time.Time `db:"instructor_response_at"  json:"instructor_response_at"`
	CreatedAt            time.Time  `db:"created_at"              json:"created_at"`
	UpdatedAt            time.Time  `db:"updated_at"              json:"updated_at"`
}

// =============================================================================
// NOTIFICATIONS — DB MODELS
// =============================================================================

type Notification struct {
	ID             string              `db:"id"              json:"id"`
	UserID         string              `db:"user_id"         json:"user_id"`
	Type           string              `db:"type"            json:"type"`
	Title          string              `db:"title"           json:"title"`
	Body           string              `db:"body"            json:"body"`
	Data           []byte              `db:"data"            json:"-"` // JSONB raw
	ActionURL      *string             `db:"action_url"      json:"action_url"`
	Channel        NotificationChannel `db:"channel"         json:"channel"`
	IsRead         bool                `db:"is_read"         json:"is_read"`
	ReadAt         *time.Time          `db:"read_at"         json:"read_at"`
	SentAt         *time.Time          `db:"sent_at"         json:"sent_at"`
	DeliveryStatus string              `db:"delivery_status" json:"delivery_status"`
	CreatedAt      time.Time           `db:"created_at"      json:"created_at"`
}

type NotificationPreference struct {
	ID         string               `db:"id"          json:"id"`
	UserID     string               `db:"user_id"     json:"user_id"`
	Channels   NotificationChannels `db:"-"           json:"channels"`    // JSONB
	QuietHours QuietHours           `db:"-"           json:"quiet_hours"` // JSONB
	CreatedAt  time.Time            `db:"created_at"  json:"created_at"`
	UpdatedAt  time.Time            `db:"updated_at"  json:"updated_at"`
}

type NotificationPreferenceWithRaw struct {
	NotificationPreference
	ChannelsRaw   []byte `db:"channels"`
	QuietHoursRaw []byte `db:"quiet_hours"`
}

type NotificationBroadcast struct {
	ID              string     `db:"id"               json:"id"`
	CreatedBy       string     `db:"created_by"       json:"created_by"`
	Title           string     `db:"title"            json:"title"`
	Body            string     `db:"body"             json:"body"`
	Type            string     `db:"type"             json:"type"`
	TargetType      string     `db:"target_type"      json:"target_type"`
	TargetConfig    []byte     `db:"target_config"    json:"-"` // JSONB raw
	ActionURL       *string    `db:"action_url"       json:"action_url"`
	Channels        []string   `db:"channels"         json:"channels"`
	Status          string     `db:"status"           json:"status"`
	ScheduleAt      *time.Time `db:"schedule_at"     json:"schedule_at"`
	SentAt          *time.Time `db:"sent_at"         json:"sent_at"`
	TotalRecipients int        `db:"total_recipients" json:"total_recipients"`
	TotalDelivered  int        `db:"total_delivered"  json:"total_delivered"`
	CreatedAt       time.Time  `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"       json:"updated_at"`
}

// =============================================================================
// GAMIFICATION — DB MODELS
// =============================================================================

// ─── Badge ────────────────────────────────────────────────────────────────────

type Badge struct {
	ID          string        `db:"id"          json:"id"`
	Name        string        `db:"name"        json:"name"`
	Description string        `db:"description" json:"description"`
	IconURL     string        `db:"icon_url"    json:"icon_url"`
	XPReward    int           `db:"xp_reward"   json:"xp_reward"`
	Criteria    BadgeCriteria `db:"-"         json:"criteria"` // JSONB
	Rarity      BadgeRarity   `db:"rarity"      json:"rarity"`
	Category    string        `db:"category"    json:"category"`
	IsActive    bool          `db:"is_active"   json:"is_active"`
	SortOrder   int           `db:"sort_order"  json:"sort_order"`
	CreatedAt   time.Time     `db:"created_at"  json:"created_at"`
	UpdatedAt   time.Time     `db:"updated_at"  json:"updated_at"`
}

type BadgeWithRaw struct {
	Badge
	CriteriaRaw []byte `db:"criteria"`
}

// ─── User Badge ───────────────────────────────────────────────────────────────

type UserBadge struct {
	ID        string    `db:"id"         json:"id"`
	UserID    string    `db:"user_id"    json:"user_id"`
	BadgeID   string    `db:"badge_id"   json:"badge_id"`
	XPAwarded int       `db:"xp_awarded" json:"xp_awarded"`
	EarnedAt  time.Time `db:"earned_at"  json:"earned_at"`
}

// ─── XP History ───────────────────────────────────────────────────────────────

type XPHistory struct {
	ID          string    `db:"id"          json:"id"`
	UserID      string    `db:"user_id"     json:"user_id"`
	XP          int       `db:"xp"          json:"xp"`
	Source      string    `db:"source"      json:"source"`
	Description string    `db:"description" json:"description"`
	RefID       *string   `db:"ref_id"      json:"ref_id"`
	EarnedAt    time.Time `db:"earned_at"   json:"earned_at"`
}

// ─── Leaderboard Snapshot ─────────────────────────────────────────────────────

type LeaderboardSnapshot struct {
	ID         int64     `db:"id"          json:"id"`
	Type       string    `db:"type"        json:"type"`
	Period     string    `db:"period"      json:"period"`
	PeriodKey  string    `db:"period_key"  json:"period_key"`
	UserID     string    `db:"user_id"     json:"user_id"`
	Score      int64     `db:"score"       json:"score"`
	Rank       int       `db:"rank"        json:"rank"`
	ContextID  *string   `db:"context_id"  json:"context_id"`
	ComputedAt time.Time `db:"computed_at" json:"computed_at"`
}
