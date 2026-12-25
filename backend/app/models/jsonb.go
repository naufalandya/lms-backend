package model

import "encoding/json"

// =============================================================================
// JSONB FIELD TYPES
// Strongly-typed structs for JSONB columns in PostgreSQL
// =============================================================================

// ─── User ────────────────────────────────────────────────────────────────────

type UserPreferences struct {
	Language          string  `json:"language"`
	NotificationEmail bool    `json:"notification_email"`
	NotificationPush  bool    `json:"notification_push"`
	PlaybackSpeed     float64 `json:"playback_speed"`
	VideoQuality      string  `json:"video_quality"`
}

// ─── Package / Subscription ──────────────────────────────────────────────────

type PackageLimits struct {
	MaxCourses        int    `json:"max_courses"`
	MaxQuizAttempts   int    `json:"max_quiz_attempts"`
	VideoQuality      string `json:"video_quality"`
	StorageMB         int    `json:"storage_mb"`
	DownloadMaterials bool   `json:"download_materials"`
	Certificate       bool   `json:"certificate"`
	AIRecommendation  bool   `json:"ai_recommendation"`
	OfflineAccess     bool   `json:"offline_access"`
	APIAccess         bool   `json:"api_access"`
	TeamManagement    bool   `json:"team_management"`
	CustomBranding    bool   `json:"custom_branding"`
	SSO               bool   `json:"sso"`
	PrioritySupport   bool   `json:"priority_support"`
}

// ─── Video ───────────────────────────────────────────────────────────────────

type VideoQuality struct {
	URL       string `json:"url"`
	Bitrate   string `json:"bitrate"`
	SizeBytes int64  `json:"size_bytes"`
}

type VideoQualities struct {
	P480  *VideoQuality `json:"480p,omitempty"`
	P720  *VideoQuality `json:"720p,omitempty"`
	P1080 *VideoQuality `json:"1080p,omitempty"`
	P4K   *VideoQuality `json:"4k,omitempty"`
}

type VideoChapter struct {
	Title        string `json:"title"`
	StartSeconds int    `json:"start_seconds"`
}

type VideoSubtitleEntry struct {
	Language string `json:"language"`
	Label    string `json:"label"`
	URL      string `json:"url"`
	Format   string `json:"format"`
	IsAuto   bool   `json:"is_auto"`
}

// ─── Course ──────────────────────────────────────────────────────────────────

// ─── Quiz / Question ─────────────────────────────────────────────────────────

type QuestionContent struct {
	Text            string  `json:"text"`
	ImageURL        *string `json:"image_url,omitempty"`
	VideoSnippetURL *string `json:"video_snippet_url,omitempty"`
	VideoStartSec   *int    `json:"video_start_sec,omitempty"`
	VideoEndSec     *int    `json:"video_end_sec,omitempty"`
}

type QuestionOption struct {
	ID        string  `json:"id"`
	Text      string  `json:"text"`
	ImageURL  *string `json:"image_url,omitempty"`
	IsCorrect bool    `json:"is_correct"`
}

type MatchingPair struct {
	Left  string `json:"left"`
	Right string `json:"right"`
}

// CorrectAnswer is stored per question type:
//   MC:           { "correct_option": "b" }
//   multi_select: { "correct_options": ["a","b","d"] }
//   true_false:   { "correct": "true" }
//   short_answer: { "accepted_answers": [...], "case_sensitive": false }
//   fill_blank:   { "accepted_answers": [...] }
//   ordering:     { "correct_order": ["id1","id2","id3"] }
//   matching:     { "pairs": [{left, right}] }
//   essay:        null
type CorrectAnswerMC struct {
	CorrectOption string `json:"correct_option"`
}
type CorrectAnswerMultiSelect struct {
	CorrectOptions []string `json:"correct_options"`
}
type CorrectAnswerTrueFalse struct {
	Correct string `json:"correct"`
}
type CorrectAnswerShortAnswer struct {
	AcceptedAnswers []string `json:"accepted_answers"`
	CaseSensitive   bool     `json:"case_sensitive"`
}
type CorrectAnswerFillBlank struct {
	AcceptedAnswers []string `json:"accepted_answers"`
}
type CorrectAnswerOrdering struct {
	CorrectOrder []string `json:"correct_order"`
}
type CorrectAnswerMatching struct {
	Pairs []MatchingPair `json:"pairs"`
}

// StudentAnswer (stored in answers.answer JSONB)
type AnswerPayloadMC struct {
	SelectedOption string `json:"selected_option"`
}
type AnswerPayloadMultiSelect struct {
	SelectedOptions []string `json:"selected_options"`
}
type AnswerPayloadTrueFalse struct {
	Answer string `json:"answer"`
}
type AnswerPayloadText struct {
	Text string `json:"text"`
}
type AnswerPayloadOrdering struct {
	Order []string `json:"order"`
}
type AnswerPayloadMatching struct {
	Pairs []MatchingPair `json:"pairs"`
}

// ─── Grading ─────────────────────────────────────────────────────────────────

type GradeWeights struct {
	Quizzes       float64 `json:"quizzes"`
	Assignments   float64 `json:"assignments"`
	Participation float64 `json:"participation"`
	FinalExam     float64 `json:"final_exam"`
}

type LetterGradeRule struct {
	Grade      string  `json:"grade"`
	MinPercent float64 `json:"min_percent"`
	MaxPercent float64 `json:"max_percent"`
	GPA        float64 `json:"gpa"`
}

// ─── Assignment Rubric ───────────────────────────────────────────────────────

type RubricCriteria struct {
	Criteria    string `json:"criteria"`
	MaxPoints   int    `json:"max_points"`
	Description string `json:"description"`
}

type RubricScore struct {
	Criteria string  `json:"criteria"`
	Points   float64 `json:"points"`
	Comment  string  `json:"comment"`
}

// ─── Notification ────────────────────────────────────────────────────────────

type NotificationChannelConfig struct {
	Enabled bool     `json:"enabled"`
	Types   []string `json:"types"`
}

type NotificationChannels struct {
	Email NotificationChannelConfig `json:"email"`
	Push  NotificationChannelConfig `json:"push"`
	InApp NotificationChannelConfig `json:"in_app"`
}

type QuietHours struct {
	Enabled   bool   `json:"enabled"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
	Timezone  string `json:"timezone"`
}

// ─── Media Variants ──────────────────────────────────────────────────────────

type MediaVariants struct {
	Thumbnail string `json:"thumbnail,omitempty"`
	Medium    string `json:"medium,omitempty"`
	Large     string `json:"large,omitempty"`
	Original  string `json:"original,omitempty"`
}

// ─── Watch Session ───────────────────────────────────────────────────────────

type WatchedSegment struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// ─── Leaderboard / Badge Criteria ────────────────────────────────────────────

type BadgeCriteria struct {
	Type            string  `json:"type"`
	Threshold       int     `json:"threshold,omitempty"`
	MinScorePercent float64 `json:"min_score_percent,omitempty"`
	Count           int     `json:"count,omitempty"`
}

// ─── System Settings value wrapper ───────────────────────────────────────────

// SystemSettingValue wraps a raw JSON value from system_settings.value
type SystemSettingValue = json.RawMessage

// ─── Analytics ───────────────────────────────────────────────────────────────

type PackageDistribution struct {
	Free       int `json:"free"`
	Basic      int `json:"basic"`
	Pro        int `json:"pro"`
	Enterprise int `json:"enterprise"`
}

type OptionDistribution map[string]int
