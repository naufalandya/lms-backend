package model

import (
	"database/sql"
	"time"
)

// =============================================================================
// QUIZ ENGINE — DB MODELS
// =============================================================================

// ─── Quiz ─────────────────────────────────────────────────────────────────────

type Quiz struct {
	ID                 string           `db:"id"                   json:"id"`
	TopicID            string           `db:"topic_id"             json:"topic_id"`
	Title              string           `db:"title"                json:"title"`
	Description        *string          `db:"description"          json:"description"`
	Instructions       *string          `db:"instructions"         json:"instructions"`
	TimeLimitMinutes   int              `db:"time_limit_minutes"   json:"time_limit_minutes"`
	PassingScore       int              `db:"passing_score"        json:"passing_score"`
	MaxAttempts        int              `db:"max_attempts"         json:"max_attempts"`
	ShuffleQuestions   bool             `db:"shuffle_questions"    json:"shuffle_questions"`
	ShuffleOptions     bool             `db:"shuffle_options"      json:"shuffle_options"`
	ShowCorrectAnswers ShowAnswerPolicy `db:"show_correct_answers" json:"show_correct_answers"`
	ShowExplanations   bool             `db:"show_explanations"    json:"show_explanations"`
	AllowReview        bool             `db:"allow_review"         json:"allow_review"`
	RequiredToAdvance  bool             `db:"required_to_advance"  json:"required_to_advance"`
	IsProctored        bool             `db:"is_proctored"         json:"is_proctored"`
	TotalPoints        int              `db:"total_points"         json:"total_points"`
	QuestionCount      int              `db:"question_count"       json:"question_count"`
	// Denormalized stats
	TotalAttempts int       `db:"total_attempts"       json:"total_attempts"`
	AvgScore      float64   `db:"avg_score"            json:"avg_score"`
	PassRate      float64   `db:"pass_rate"            json:"pass_rate"`
	IsActive      bool      `db:"is_active"            json:"is_active"`
	CreatedAt     time.Time `db:"created_at"           json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at"           json:"updated_at"`
}

// ─── Question ────────────────────────────────────────────────────────────────

type Question struct {
	ID                    string           `db:"id"                     json:"id"`
	QuizID                string           `db:"quiz_id"                json:"quiz_id"`
	Type                  QuestionType     `db:"type"                   json:"type"`
	Content               QuestionContent  `db:"-"                   json:"content"`          // JSONB
	Options               []QuestionOption `db:"-"                  json:"options,omitempty"` // JSONB (for MC/multi_select)
	CorrectAnswer         sql.RawBytes     `db:"correct_answer"         json:"-"`             // JSONB — private
	Explanation           *string          `db:"explanation"            json:"explanation"`
	Points                int              `db:"points"                 json:"points"`
	Difficulty            Difficulty       `db:"difficulty"             json:"difficulty"`
	SortOrder             int              `db:"sort_order"             json:"sort_order"`
	Tags                  []string         `db:"tags"                   json:"tags"`
	TimeLimitSeconds      *int             `db:"time_limit_seconds"     json:"time_limit_seconds"`
	MinWords              *int             `db:"min_words"              json:"min_words"`
	MaxWords              *int             `db:"max_words"              json:"max_words"`
	GradingRubric         *string          `db:"grading_rubric"         json:"grading_rubric"`
	RequiresManualGrading bool             `db:"requires_manual_grading" json:"requires_manual_grading"`
	Pairs                 []MatchingPair   `db:"-"                     json:"pairs,omitempty"` // JSONB — for matching type
	CreatedAt             time.Time        `db:"created_at"             json:"created_at"`
	UpdatedAt             time.Time        `db:"updated_at"             json:"updated_at"`
}

type QuestionWithRaw struct {
	Question
	ContentRaw       []byte `db:"content"`
	OptionsRaw       []byte `db:"options"`
	CorrectAnswerRaw []byte `db:"correct_answer"`
	PairsRaw         []byte `db:"pairs"`
}

// QuestionForStudent strips correct_answer before returning to student
type QuestionForStudent struct {
	ID               string          `json:"id"`
	QuizID           string          `json:"quiz_id"`
	Type             QuestionType    `json:"type"`
	Content          QuestionContent `json:"content"`
	Options          []StudentOption `json:"options,omitempty"` // no is_correct field
	Points           int             `json:"points"`
	Difficulty       Difficulty      `json:"difficulty"`
	SortOrder        int             `json:"sort_order"`
	TimeLimitSeconds *int            `json:"time_limit_seconds"`
	MinWords         *int            `json:"min_words,omitempty"`
	MaxWords         *int            `json:"max_words,omitempty"`
}

type StudentOption struct {
	ID       string  `json:"id"`
	Text     string  `json:"text"`
	ImageURL *string `json:"image_url,omitempty"`
}

// ─── Quiz Attempt ─────────────────────────────────────────────────────────────

type QuizAttempt struct {
	ID               string        `db:"id"                 json:"id"`
	QuizID           string        `db:"quiz_id"            json:"quiz_id"`
	UserID           string        `db:"user_id"            json:"user_id"`
	EnrollmentID     *string       `db:"enrollment_id"      json:"enrollment_id"`
	AttemptNumber    int           `db:"attempt_number"     json:"attempt_number"`
	Status           AttemptStatus `db:"status"             json:"status"`
	Score            *float64      `db:"score"              json:"score"`
	MaxScore         *float64      `db:"max_score"          json:"max_score"`
	Percentage       *float64      `db:"percentage"         json:"percentage"`
	Passed           *bool         `db:"passed"             json:"passed"`
	TimeSpentSeconds *int          `db:"time_spent_seconds" json:"time_spent_seconds"`
	GradingStatus    GradingStatus `db:"grading_status"     json:"grading_status"`
	QuestionOrder    []string      `db:"-"                  json:"question_order"` // JSONB
	SubmittedAt      *time.Time    `db:"submitted_at"       json:"submitted_at"`
	StartedAt        time.Time     `db:"started_at"         json:"started_at"`
	ExpiresAt        *time.Time    `db:"expires_at"         json:"expires_at"`
	IP               *string       `db:"ip"                 json:"-"`
	Device           *Platform     `db:"device"             json:"device"`
	CreatedAt        time.Time     `db:"created_at"         json:"created_at"`
	UpdatedAt        time.Time     `db:"updated_at"         json:"updated_at"`
}

type QuizAttemptWithRaw struct {
	QuizAttempt
	QuestionOrderRaw []byte `db:"question_order"`
}

// ─── Answer ──────────────────────────────────────────────────────────────────

type Answer struct {
	ID                 string     `db:"id"                   json:"id"`
	AttemptID          string     `db:"attempt_id"           json:"attempt_id"`
	QuestionID         string     `db:"question_id"          json:"question_id"`
	Answer             []byte     `db:"answer"               json:"-"` // JSONB raw — varies by type
	IsCorrect          *bool      `db:"is_correct"           json:"is_correct"`
	IsPartiallyCorrect bool       `db:"is_partially_correct" json:"is_partially_correct"`
	PointsEarned       float64    `db:"points_earned"        json:"points_earned"`
	PointsMax          float64    `db:"points_max"           json:"points_max"`
	Feedback           *string    `db:"feedback"             json:"feedback"`
	TimeSpentSec       *int       `db:"time_spent_sec"       json:"time_spent_sec"`
	GradedBy           *string    `db:"graded_by"            json:"graded_by"`
	GradedAt           *time.Time `db:"graded_at"            json:"graded_at"`
	CreatedAt          time.Time  `db:"created_at"           json:"created_at"`
}
