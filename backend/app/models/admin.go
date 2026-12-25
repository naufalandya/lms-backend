package model

import "time"

// =============================================================================
// ADMIN & SYSTEM — DB MODELS
// =============================================================================

// ─── Report ───────────────────────────────────────────────────────────────────

type Report struct {
	ID             string       `db:"id"              json:"id"`
	ReporterID     string       `db:"reporter_id"     json:"reporter_id"`
	ResourceType   ResourceType `db:"resource_type"   json:"resource_type"`
	ResourceID     string       `db:"resource_id"     json:"resource_id"`
	Reason         ReportReason `db:"reason"          json:"reason"`
	Description    *string      `db:"description"     json:"description"`
	Status         ReportStatus `db:"status"          json:"status"`
	Priority       string       `db:"priority"        json:"priority"`
	ResolvedBy     *string      `db:"resolved_by"     json:"resolved_by"`
	ResolutionNote *string      `db:"resolution_note" json:"resolution_note"`
	ActionTaken    *string      `db:"action_taken"    json:"action_taken"`
	ResolvedAt     *time.Time   `db:"resolved_at"     json:"resolved_at"`
	CreatedAt      time.Time    `db:"created_at"      json:"created_at"`
	UpdatedAt      time.Time    `db:"updated_at"      json:"updated_at"`
}

// ─── Moderation Action ────────────────────────────────────────────────────────

type ModerationAction struct {
	ID          string    `db:"id"           json:"id"`
	ModeratorID string    `db:"moderator_id" json:"moderator_id"`
	ReportID    *string   `db:"report_id"    json:"report_id"`
	Action      string    `db:"action"       json:"action"`
	TargetType  string    `db:"target_type"  json:"target_type"`
	TargetID    string    `db:"target_id"    json:"target_id"`
	Reason      *string   `db:"reason"       json:"reason"`
	Notes       *string   `db:"notes"        json:"notes"`
	CreatedAt   time.Time `db:"created_at"   json:"created_at"`
}

// ─── Audit Log ────────────────────────────────────────────────────────────────

type AuditLog struct {
	ID           int64     `db:"id"            json:"id"`
	ActorID      string    `db:"actor_id"      json:"actor_id"`
	ActorRole    string    `db:"actor_role"    json:"actor_role"`
	ActorName    *string   `db:"actor_name"    json:"actor_name"`
	Action       string    `db:"action"        json:"action"`
	ResourceType *string   `db:"resource_type" json:"resource_type"`
	ResourceID   *string   `db:"resource_id"   json:"resource_id"`
	OldValues    []byte    `db:"old_values"    json:"-"` // JSONB raw
	NewValues    []byte    `db:"new_values"    json:"-"` // JSONB raw
	Metadata     []byte    `db:"metadata"      json:"-"` // JSONB raw
	IP           *string   `db:"ip"            json:"ip"`
	UserAgent    *string   `db:"user_agent"    json:"user_agent"`
	RequestID    *string   `db:"request_id"    json:"request_id"`
	Timestamp    time.Time `db:"timestamp"     json:"timestamp"`
}

// ─── Webhook ─────────────────────────────────────────────────────────────────

type Webhook struct {
	ID              string     `db:"id"                json:"id"`
	Name            string     `db:"name"              json:"name"`
	URL             string     `db:"url"               json:"url"`
	SecretHash      string     `db:"secret_hash"       json:"-"`
	Events          []string   `db:"events"            json:"events"`
	IsActive        bool       `db:"is_active"         json:"is_active"`
	TimeoutSeconds  int        `db:"timeout_seconds"   json:"timeout_seconds"`
	MaxRetries      int        `db:"max_retries"       json:"max_retries"`
	Headers         []byte     `db:"headers"           json:"-"` // JSONB raw
	TotalDeliveries int        `db:"total_deliveries"  json:"total_deliveries"`
	SuccessCount    int        `db:"success_count"     json:"success_count"`
	FailureCount    int        `db:"failure_count"     json:"failure_count"`
	LastTriggeredAt *time.Time `db:"last_triggered_at" json:"last_triggered_at"`
	CreatedBy       string     `db:"created_by"        json:"created_by"`
	CreatedAt       time.Time  `db:"created_at"        json:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"        json:"updated_at"`
}

// ─── Webhook Delivery ─────────────────────────────────────────────────────────

type WebhookDelivery struct {
	ID           string        `db:"id"            json:"id"`
	WebhookID    string        `db:"webhook_id"    json:"webhook_id"`
	Event        string        `db:"event"         json:"event"`
	Payload      []byte        `db:"payload"       json:"-"` // JSONB raw
	Status       WebhookStatus `db:"status"        json:"status"`
	HTTPStatus   *int          `db:"http_status"   json:"http_status"`
	ResponseBody *string       `db:"response_body" json:"response_body"`
	AttemptCount int           `db:"attempt_count" json:"attempt_count"`
	NextRetryAt  *time.Time    `db:"next_retry_at" json:"next_retry_at"`
	DurationMS   *int          `db:"duration_ms"   json:"duration_ms"`
	ErrorMessage *string       `db:"error_message" json:"error_message"`
	TriggeredAt  time.Time     `db:"triggered_at"  json:"triggered_at"`
	CompletedAt  *time.Time    `db:"completed_at"  json:"completed_at"`
}

// ─── System Setting ───────────────────────────────────────────────────────────

type SystemSetting struct {
	Key         string    `db:"key"         json:"key"`
	Value       []byte    `db:"value"       json:"value"` // JSONB raw — can be any JSON value
	Description *string   `db:"description" json:"description"`
	Category    string    `db:"category"    json:"category"`
	IsPublic    bool      `db:"is_public"   json:"is_public"`
	UpdatedBy   *string   `db:"updated_by"  json:"updated_by"`
	UpdatedAt   time.Time `db:"updated_at"  json:"updated_at"`
}

// ─── Feature Flag ─────────────────────────────────────────────────────────────

type FeatureFlag struct {
	ID              string    `db:"id"               json:"id"`
	Key             string    `db:"key"              json:"key"`
	Name            string    `db:"name"             json:"name"`
	Description     *string   `db:"description"      json:"description"`
	IsEnabled       bool      `db:"is_enabled"       json:"is_enabled"`
	RolloutPercent  int       `db:"rollout_percent"  json:"rollout_percent"`
	AllowedRoles    []string  `db:"allowed_roles"    json:"allowed_roles"`
	AllowedPackages []string  `db:"allowed_packages" json:"allowed_packages"`
	AllowedUserIDs  []string  `db:"allowed_user_ids" json:"allowed_user_ids"`
	Metadata        []byte    `db:"metadata"         json:"-"` // JSONB raw
	UpdatedBy       *string   `db:"updated_by"       json:"updated_by"`
	CreatedAt       time.Time `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"       json:"updated_at"`
}

// ─── Email Template ───────────────────────────────────────────────────────────

type EmailTemplate struct {
	ID        string    `db:"id"         json:"id"`
	Key       string    `db:"key"        json:"key"`
	Name      string    `db:"name"       json:"name"`
	Subject   string    `db:"subject"    json:"subject"`
	HTMLBody  string    `db:"html_body"  json:"html_body"`
	TextBody  *string   `db:"text_body"  json:"text_body"`
	Variables []string  `db:"variables"  json:"variables"`
	IsActive  bool      `db:"is_active"  json:"is_active"`
	UpdatedBy *string   `db:"updated_by" json:"updated_by"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

// ─── Announcement ─────────────────────────────────────────────────────────────

type Announcement struct {
	ID           string     `db:"id"            json:"id"`
	Title        string     `db:"title"         json:"title"`
	Body         string     `db:"body"          json:"body"`
	Type         string     `db:"type"          json:"type"`
	TargetType   string     `db:"target_type"   json:"target_type"`
	TargetConfig []byte     `db:"target_config" json:"-"` // JSONB raw
	ActionURL    *string    `db:"action_url"    json:"action_url"`
	IsActive     bool       `db:"is_active"     json:"is_active"`
	IsPinned     bool       `db:"is_pinned"     json:"is_pinned"`
	PublishedAt  *time.Time `db:"published_at"  json:"published_at"`
	ExpiresAt    *time.Time `db:"expires_at"    json:"expires_at"`
	CreatedBy    string     `db:"created_by"    json:"created_by"`
	CreatedAt    time.Time  `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time  `db:"updated_at"    json:"updated_at"`
}

// =============================================================================
// ANALYTICS — DB MODELS
// =============================================================================

type AnalyticsDailyPlatform struct {
	ID                    int64     `db:"id"                     json:"id"`
	Date                  string    `db:"date"                   json:"date"` // DATE as string yyyy-mm-dd
	TotalUsers            int       `db:"total_users"            json:"total_users"`
	NewUsers              int       `db:"new_users"              json:"new_users"`
	ActiveUsers           int       `db:"active_users"           json:"active_users"`
	NewSubscriptions      int       `db:"new_subscriptions"      json:"new_subscriptions"`
	ActiveSubscriptions   int       `db:"active_subscriptions"   json:"active_subscriptions"`
	ChurnedSubscriptions  int       `db:"churned_subscriptions"  json:"churned_subscriptions"`
	Revenue               int64     `db:"revenue"                json:"revenue"`
	NewEnrollments        int       `db:"new_enrollments"        json:"new_enrollments"`
	CourseCompletions     int       `db:"course_completions"     json:"course_completions"`
	VideoHoursWatched     float64   `db:"video_hours_watched"    json:"video_hours_watched"`
	QuizAttempts          int       `db:"quiz_attempts"          json:"quiz_attempts"`
	AssignmentSubmissions int       `db:"assignment_submissions" json:"assignment_submissions"`
	CertificatesIssued    int       `db:"certificates_issued"    json:"certificates_issued"`
	CommentsPosted        int       `db:"comments_posted"        json:"comments_posted"`
	ByPackage             []byte    `db:"by_package"             json:"-"` // JSONB
	ComputedAt            time.Time `db:"computed_at"            json:"computed_at"`
}

type AnalyticsDailyCourse struct {
	ID                int64     `db:"id"                  json:"id"`
	Date              string    `db:"date"                json:"date"`
	CourseID          string    `db:"course_id"           json:"course_id"`
	NewEnrollments    int       `db:"new_enrollments"     json:"new_enrollments"`
	Completions       int       `db:"completions"         json:"completions"`
	VideoHoursWatched float64   `db:"video_hours_watched" json:"video_hours_watched"`
	QuizAttempts      int       `db:"quiz_attempts"       json:"quiz_attempts"`
	QuizPassRate      float64   `db:"quiz_pass_rate"      json:"quiz_pass_rate"`
	AvgProgress       float64   `db:"avg_progress"        json:"avg_progress"`
	Revenue           int64     `db:"revenue"             json:"revenue"`
	NewReviews        int       `db:"new_reviews"         json:"new_reviews"`
	AvgRating         float64   `db:"avg_rating"          json:"avg_rating"`
	ComputedAt        time.Time `db:"computed_at"         json:"computed_at"`
}

type AnalyticsQuizQuestion struct {
	ID                  int64     `db:"id"                   json:"id"`
	QuestionID          string    `db:"question_id"          json:"question_id"`
	QuizID              string    `db:"quiz_id"              json:"quiz_id"`
	TotalAnswers        int       `db:"total_answers"        json:"total_answers"`
	CorrectCount        int       `db:"correct_count"        json:"correct_count"`
	CorrectRate         float64   `db:"correct_rate"         json:"correct_rate"`
	AvgTimeSeconds      float64   `db:"avg_time_seconds"     json:"avg_time_seconds"`
	OptionDistribution  []byte    `db:"option_distribution"  json:"-"` // JSONB
	DiscriminationIndex *float64  `db:"discrimination_index" json:"discrimination_index"`
	ComputedAt          time.Time `db:"computed_at"         json:"computed_at"`
}

// ─── User Level ───────────────────────────────────────────────────────────────
// (already defined in user.go, re-exported here for clarity)
