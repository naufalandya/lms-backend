package model

import "time"

// =============================================================================
// LEARNING / PROGRESS — DB MODELS
// =============================================================================

// ─── Enrollment ──────────────────────────────────────────────────────────────

type Enrollment struct {
	ID              string     `db:"id"               json:"id"`
	UserID          string     `db:"user_id"          json:"user_id"`
	CourseID        string     `db:"course_id"        json:"course_id"`
	ProgressPercent float64    `db:"progress_percent" json:"progress_percent"`
	EnrolledAt      time.Time  `db:"enrolled_at"      json:"enrolled_at"`
	LastAccessedAt  *time.Time `db:"last_accessed_at" json:"last_accessed_at"`
	CompletedAt     *time.Time `db:"completed_at"     json:"completed_at"`
	LastTopicID     *string    `db:"last_topic_id"    json:"last_topic_id"`
	AccessUntil     *time.Time `db:"access_until"     json:"access_until"`
	IsActive        bool       `db:"is_active"        json:"is_active"`
	EnrolledVia     string     `db:"enrolled_via"     json:"enrolled_via"`
	CreatedAt       time.Time  `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"       json:"updated_at"`
}

// ─── Topic Progress ───────────────────────────────────────────────────────────

type TopicProgress struct {
	ID                   string     `db:"id"                     json:"id"`
	UserID               string     `db:"user_id"                json:"user_id"`
	TopicID              string     `db:"topic_id"               json:"topic_id"`
	EnrollmentID         string     `db:"enrollment_id"          json:"enrollment_id"`
	IsCompleted          bool       `db:"is_completed"           json:"is_completed"`
	CompletedAt          *time.Time `db:"completed_at"           json:"completed_at"`
	VideoWatchPercent    float64    `db:"video_watch_percent"    json:"video_watch_percent"`
	VideoLastPositionSec int        `db:"video_last_position_sec" json:"video_last_position_sec"`
	VideoTotalWatchedSec int        `db:"video_total_watched_sec" json:"video_total_watched_sec"`
	ArticleRead          bool       `db:"article_read"           json:"article_read"`
	ArticleReadAt        *time.Time `db:"article_read_at"        json:"article_read_at"`
	ArticleReadPercent   float64    `db:"article_read_percent"   json:"article_read_percent"`
	QuizPassed           bool       `db:"quiz_passed"            json:"quiz_passed"`
	QuizBestScore        *float64   `db:"quiz_best_score"        json:"quiz_best_score"`
	AssignmentSubmitted  bool       `db:"assignment_submitted"   json:"assignment_submitted"`
	AssignmentPassed     bool       `db:"assignment_passed"      json:"assignment_passed"`
	FirstAccessedAt      *time.Time `db:"first_accessed_at"      json:"first_accessed_at"`
	LastAccessedAt       *time.Time `db:"last_accessed_at"       json:"last_accessed_at"`
	TotalTimeSpentSec    int        `db:"total_time_spent_sec"   json:"total_time_spent_sec"`
	UpdatedAt            time.Time  `db:"updated_at"             json:"updated_at"`
}

// ─── Watch Session ────────────────────────────────────────────────────────────

type WatchSession struct {
	ID              string           `db:"id"               json:"id"`
	UserID          string           `db:"user_id"          json:"user_id"`
	VideoID         string           `db:"video_id"         json:"video_id"`
	TopicID         *string          `db:"topic_id"         json:"topic_id"`
	EnrollmentID    *string          `db:"enrollment_id"    json:"enrollment_id"`
	Quality         string           `db:"quality"          json:"quality"`
	Device          *Platform        `db:"device"           json:"device"`
	PlaybackSpeed   float64          `db:"playback_speed"   json:"playback_speed"`
	PositionSeconds int              `db:"position_seconds" json:"position_seconds"`
	WatchedSeconds  int              `db:"watched_seconds"  json:"watched_seconds"`
	TotalSeconds    int              `db:"total_seconds"    json:"total_seconds"`
	WatchPercent    float64          `db:"watch_percent"    json:"watch_percent"`
	IsCompleted     bool             `db:"is_completed"     json:"is_completed"`
	WatchedSegments []WatchedSegment `db:"-"               json:"watched_segments"` // JSONB
	StartedAt       time.Time        `db:"started_at"       json:"started_at"`
	LastUpdatedAt   time.Time        `db:"last_updated_at"  json:"last_updated_at"`
}

type WatchSessionWithRaw struct {
	WatchSession
	WatchedSegmentsRaw []byte `db:"watched_segments"`
}
