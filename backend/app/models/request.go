package model

import "time"

// =============================================================================
// REQUEST DTOs — all API request bodies
// =============================================================================

// ─── Auth ─────────────────────────────────────────────────────────────────────

type RegisterRequest struct {
	Name         string   `json:"name"          validate:"required,min=2,max=255"`
	Email        string   `json:"email"         validate:"required,email"`
	Password     string   `json:"password"      validate:"required,min=8,max=128"`
	Phone        *string  `json:"phone"         validate:"omitempty,e164"`
	Role         UserRole `json:"role"          validate:"omitempty,oneof=student instructor"`
	ReferralCode *string  `json:"referral_code" validate:"omitempty,max=20"`
}

type DeviceInfo struct {
	DeviceID  string   `json:"device_id"`
	Platform  Platform `json:"platform"   validate:"oneof=web ios android desktop"`
	UserAgent string   `json:"user_agent"`
}

type LoginRequest struct {
	Email      string     `json:"email"       validate:"required,email"`
	Password   string     `json:"password"    validate:"required"`
	DeviceInfo DeviceInfo `json:"device_info"`
}

type RefreshTokenRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type ForgotPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type ResetPasswordRequest struct {
	Token           string `json:"token"            validate:"required"`
	NewPassword     string `json:"new_password"     validate:"required,min=8,max=128"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"current_password" validate:"required"`
	NewPassword     string `json:"new_password"     validate:"required,min=8,max=128"`
	ConfirmPassword string `json:"confirm_password" validate:"required,eqfield=NewPassword"`
}

type RegisterPushTokenRequest struct {
	Token    string   `json:"token"     validate:"required"`
	Platform Platform `json:"platform"  validate:"required,oneof=web ios android desktop"`
	DeviceID string   `json:"device_id" validate:"required"`
}

// ─── User ─────────────────────────────────────────────────────────────────────

type UpdateProfileRequest struct {
	Name        *string          `json:"name"        validate:"omitempty,min=2,max=255"`
	Phone       *string          `json:"phone"       validate:"omitempty,e164"`
	Bio         *string          `json:"bio"         validate:"omitempty,max=1000"`
	Preferences *UserPreferences `json:"preferences" validate:"omitempty"`
}

type CreateUserRequest struct {
	Name             string   `json:"name"               validate:"required,min=2,max=255"`
	Email            string   `json:"email"              validate:"required,email"`
	Password         string   `json:"password"           validate:"required,min=8"`
	Role             UserRole `json:"role"               validate:"required,oneof=student instructor moderator admin"`
	PackageID        *string  `json:"package_id"         validate:"omitempty"`
	SendWelcomeEmail bool     `json:"send_welcome_email"`
}

type UpdateUserRequest struct {
	Name      *string   `json:"name"       validate:"omitempty,min=2,max=255"`
	Role      *UserRole `json:"role"       validate:"omitempty"`
	IsActive  *bool     `json:"is_active"`
	PackageID *string   `json:"package_id" validate:"omitempty"`
}

type BanUserRequest struct {
	Reason       string `json:"reason"        validate:"required,max=500"`
	DurationDays *int   `json:"duration_days" validate:"omitempty,min=1"`
	NotifyUser   bool   `json:"notify_user"`
}

type DeleteUserRequest struct {
	Reason        string `json:"reason"         validate:"required"`
	AnonymizeData bool   `json:"anonymize_data"`
}

type BulkUserActionRequest struct {
	Action  string                 `json:"action"   validate:"required,oneof=ban unban delete change_package send_notification"`
	UserIDs []string               `json:"user_ids" validate:"required,min=1,max=100"`
	Payload map[string]interface{} `json:"payload"`
}

// ─── Package / Subscription ──────────────────────────────────────────────────

type CreatePackageRequest struct {
	ID           string        `json:"id"            validate:"required,alphanum,max=30"`
	Name         string        `json:"name"          validate:"required,max=100"`
	Description  *string       `json:"description"`
	PriceMonthly int64         `json:"price_monthly" validate:"min=0"`
	PriceYearly  int64         `json:"price_yearly"  validate:"min=0"`
	Currency     string        `json:"currency"      validate:"required,len=3"`
	Features     []string      `json:"features"`
	Limits       PackageLimits `json:"limits"        validate:"required"`
	IsActive     bool          `json:"is_active"`
	IsPopular    bool          `json:"is_popular"`
	SortOrder    int           `json:"sort_order"`
	TrialDays    int           `json:"trial_days"    validate:"min=0"`
}

type SubscribeRequest struct {
	BillingCycle    BillingCycle `json:"billing_cycle"    validate:"required,oneof=monthly yearly lifetime"`
	PaymentMethod   string       `json:"payment_method"   validate:"required"`
	PaymentProvider string       `json:"payment_provider" validate:"required,oneof=xendit midtrans stripe"`
	CouponCode      *string      `json:"coupon_code"      validate:"omitempty,max=50"`
}

type CancelSubscriptionRequest struct {
	Reason            string  `json:"reason"             validate:"required,oneof=no_longer_needed too_expensive switching_platform other"`
	ReasonText        *string `json:"reason_text"        validate:"omitempty,max=500"`
	CancelImmediately bool    `json:"cancel_immediately"`
}

type CreateCouponRequest struct {
	Code               string     `json:"code"                validate:"required,alphanumunicode,max=50"`
	Type               CouponType `json:"type"                validate:"required,oneof=percentage fixed"`
	Value              float64    `json:"value"               validate:"required,gt=0"`
	MaxUses            *int       `json:"max_uses"            validate:"omitempty,min=1"`
	MaxUsesPerUser     int        `json:"max_uses_per_user"   validate:"min=1"`
	ValidFrom          time.Time  `json:"valid_from"          validate:"required"`
	ValidUntil         *time.Time `json:"valid_until"`
	ApplicablePackages []string   `json:"applicable_packages" validate:"required,min=1"`
	MinPurchaseAmount  int64      `json:"min_purchase_amount" validate:"min=0"`
	IsActive           bool       `json:"is_active"`
	Description        *string    `json:"description"         validate:"omitempty,max=500"`
}

// ─── Category ─────────────────────────────────────────────────────────────────

type CreateCategoryRequest struct {
	Name        string  `json:"name"        validate:"required,max=100"`
	Slug        string  `json:"slug"        validate:"required,max=120"`
	Description *string `json:"description" validate:"omitempty,max=1000"`
	IconURL     *string `json:"icon_url"    validate:"omitempty,url"`
	ParentID    *string `json:"parent_id"`
	SortOrder   int     `json:"sort_order"`
	IsActive    bool    `json:"is_active"`
}

// ─── Course ───────────────────────────────────────────────────────────────────

type CreateCourseRequest struct {
	Title                string      `json:"title"                  validate:"required,min=5,max=500"`
	Description          *string     `json:"description"            validate:"omitempty,max=10000"`
	ShortDescription     *string     `json:"short_description"      validate:"omitempty,max=500"`
	CategoryID           string      `json:"category_id"            validate:"required"`
	SubcategoryID        *string     `json:"subcategory_id"`
	Level                CourseLevel `json:"level"                  validate:"required,oneof=beginner intermediate advanced all"`
	Language             string      `json:"language"               validate:"required,max=10"`
	Tags                 []string    `json:"tags"                   validate:"omitempty,max=10"`
	WhatYouWillLearn     []string    `json:"what_you_will_learn"    validate:"omitempty,max=20"`
	Requirements         []string    `json:"requirements"           validate:"omitempty,max=20"`
	TargetAudience       []string    `json:"target_audience"        validate:"omitempty,max=10"`
	RequiredPackages     []string    `json:"required_packages"      validate:"omitempty"`
	IsFree               bool        `json:"is_free"`
	CertificateAvailable bool        `json:"certificate_available"`
}

type UpdateCourseRequest struct {
	Title                *string      `json:"title"                  validate:"omitempty,min=5,max=500"`
	Description          *string      `json:"description"            validate:"omitempty,max=10000"`
	ShortDescription     *string      `json:"short_description"      validate:"omitempty,max=500"`
	CategoryID           *string      `json:"category_id"`
	SubcategoryID        *string      `json:"subcategory_id"`
	Level                *CourseLevel `json:"level"                  validate:"omitempty,oneof=beginner intermediate advanced all"`
	Language             *string      `json:"language"               validate:"omitempty,max=10"`
	Tags                 []string     `json:"tags"                   validate:"omitempty,max=10"`
	WhatYouWillLearn     []string     `json:"what_you_will_learn"`
	Requirements         []string     `json:"requirements"`
	TargetAudience       []string     `json:"target_audience"`
	RequiredPackages     []string     `json:"required_packages"`
	IsFree               *bool        `json:"is_free"`
	CertificateAvailable *bool        `json:"certificate_available"`
}

type CourseRejectRequest struct {
	Reasons          []string `json:"reasons"           validate:"required,min=1"`
	Message          string   `json:"message"           validate:"required,min=10,max=2000"`
	NotifyInstructor bool     `json:"notify_instructor"`
}

// ─── Subject ─────────────────────────────────────────────────────────────────

type CreateSubjectRequest struct {
	Title         string  `json:"title"          validate:"required,min=2,max=500"`
	Description   *string `json:"description"    validate:"omitempty,max=2000"`
	SortOrder     int     `json:"sort_order"     validate:"min=0"`
	IsFreePreview bool    `json:"is_free_preview"`
}

type UpdateSubjectRequest struct {
	Title         *string `json:"title"          validate:"omitempty,min=2,max=500"`
	Description   *string `json:"description"    validate:"omitempty,max=2000"`
	SortOrder     *int    `json:"sort_order"`
	IsFreePreview *bool   `json:"is_free_preview"`
}

type ReorderRequest struct {
	Order []ReorderItem `json:"order" validate:"required,min=1"`
}

type ReorderItem struct {
	ID    string `json:"id"    validate:"required"`
	Order int    `json:"order" validate:"min=0"`
}

// ─── Topic ───────────────────────────────────────────────────────────────────

type CreateTopicRequest struct {
	Title                    string       `json:"title"                      validate:"required,min=2,max=500"`
	Description              *string      `json:"description"                validate:"omitempty,max=2000"`
	SortOrder                int          `json:"sort_order"                 validate:"min=0"`
	MaterialType             MaterialType `json:"material_type"              validate:"required,oneof=video article pdf image audio mixed external_link"`
	IsFreePreview            bool         `json:"is_free_preview"`
	IsMandatory              bool         `json:"is_mandatory"`
	EstimatedDurationMinutes int          `json:"estimated_duration_minutes" validate:"min=0"`
}

type UpdateTopicRequest struct {
	Title                    *string       `json:"title"                      validate:"omitempty,min=2,max=500"`
	Description              *string       `json:"description"                validate:"omitempty,max=2000"`
	SortOrder                *int          `json:"sort_order"`
	MaterialType             *MaterialType `json:"material_type"`
	IsFreePreview            *bool         `json:"is_free_preview"`
	IsMandatory              *bool         `json:"is_mandatory"`
	EstimatedDurationMinutes *int          `json:"estimated_duration_minutes" validate:"omitempty,min=0"`
}

// ─── Video ───────────────────────────────────────────────────────────────────

type InitChunkedUploadRequest struct {
	TopicID       string `json:"topic_id"        validate:"required"`
	Title         string `json:"title"           validate:"required,max=500"`
	FileName      string `json:"file_name"       validate:"required"`
	FileSizeBytes int64  `json:"file_size_bytes" validate:"required,min=1"`
	MimeType      string `json:"mime_type"       validate:"required"`
	TotalChunks   int    `json:"total_chunks"    validate:"required,min=1"`
}

type CompleteChunkedUploadRequest struct {
	UploadID string       `json:"upload_id" validate:"required"`
	Parts    []UploadPart `json:"parts"     validate:"required,min=1"`
}

type UploadPart struct {
	PartNumber int    `json:"part_number" validate:"required,min=1"`
	ETag       string `json:"etag"        validate:"required"`
}

type UpdateVideoRequest struct {
	Title       *string        `json:"title"       validate:"omitempty,max=500"`
	Description *string        `json:"description" validate:"omitempty,max=5000"`
	Chapters    []VideoChapter `json:"chapters"`
}

// ─── Quiz ─────────────────────────────────────────────────────────────────────

type CreateQuizRequest struct {
	Title              string           `json:"title"                validate:"required,min=2,max=500"`
	Description        *string          `json:"description"          validate:"omitempty,max=2000"`
	Instructions       *string          `json:"instructions"         validate:"omitempty,max=5000"`
	TimeLimitMinutes   int              `json:"time_limit_minutes"   validate:"min=0"`
	PassingScore       int              `json:"passing_score"        validate:"min=0,max=100"`
	MaxAttempts        int              `json:"max_attempts"         validate:"min=-1"`
	ShuffleQuestions   bool             `json:"shuffle_questions"`
	ShuffleOptions     bool             `json:"shuffle_options"`
	ShowCorrectAnswers ShowAnswerPolicy `json:"show_correct_answers" validate:"required,oneof=after_submission after_passing never"`
	ShowExplanations   bool             `json:"show_explanations"`
	IsProctored        bool             `json:"is_proctored"`
	AllowReview        bool             `json:"allow_review"`
	RequiredToAdvance  bool             `json:"required_to_advance"`
}

type UpdateQuizRequest struct {
	Title              *string           `json:"title"               validate:"omitempty,min=2,max=500"`
	Description        *string           `json:"description"`
	Instructions       *string           `json:"instructions"`
	TimeLimitMinutes   *int              `json:"time_limit_minutes"  validate:"omitempty,min=0"`
	PassingScore       *int              `json:"passing_score"       validate:"omitempty,min=0,max=100"`
	MaxAttempts        *int              `json:"max_attempts"        validate:"omitempty,min=-1"`
	ShuffleQuestions   *bool             `json:"shuffle_questions"`
	ShuffleOptions     *bool             `json:"shuffle_options"`
	ShowCorrectAnswers *ShowAnswerPolicy `json:"show_correct_answers"`
	ShowExplanations   *bool             `json:"show_explanations"`
	IsProctored        *bool             `json:"is_proctored"`
	AllowReview        *bool             `json:"allow_review"`
	RequiredToAdvance  *bool             `json:"required_to_advance"`
	IsActive           *bool             `json:"is_active"`
}

type CreateQuestionRequest struct {
	Type                  QuestionType     `json:"type"                    validate:"required"`
	Content               QuestionContent  `json:"content"                 validate:"required"`
	Options               []QuestionOption `json:"options"                 validate:"omitempty"`
	CorrectAnswer         interface{}      `json:"correct_answer"` // varies by type
	Explanation           *string          `json:"explanation"             validate:"omitempty,max=2000"`
	Points                int              `json:"points"                  validate:"required,min=1"`
	Difficulty            Difficulty       `json:"difficulty"              validate:"required,oneof=easy medium hard"`
	SortOrder             int              `json:"sort_order"              validate:"min=0"`
	Tags                  []string         `json:"tags"                    validate:"omitempty,max=10"`
	TimeLimitSeconds      *int             `json:"time_limit_seconds"      validate:"omitempty,min=10"`
	MinWords              *int             `json:"min_words"               validate:"omitempty,min=0"`
	MaxWords              *int             `json:"max_words"               validate:"omitempty,min=1"`
	GradingRubric         *string          `json:"grading_rubric"          validate:"omitempty,max=2000"`
	RequiresManualGrading bool             `json:"requires_manual_grading"`
	Pairs                 []MatchingPair   `json:"pairs"                   validate:"omitempty"`
}

type SubmitAnswerRequest struct {
	QuestionID       string      `json:"question_id"        validate:"required"`
	Answer           interface{} `json:"answer"             validate:"required"` // varies by type
	TimeSpentSeconds *int        `json:"time_spent_seconds" validate:"omitempty,min=0"`
}

type FinalizeAttemptRequest struct {
	TimeSpentSeconds int `json:"time_spent_seconds" validate:"min=0"`
}

type ManualGradeAnswerRequest struct {
	PointsAwarded float64 `json:"points_awarded" validate:"required,min=0"`
	MaxPoints     float64 `json:"max_points"     validate:"required,min=0"`
	Feedback      string  `json:"feedback"       validate:"required,min=5,max=2000"`
	GradeNote     *string `json:"grade_note"     validate:"omitempty,max=500"`
}

// ─── Assignment ───────────────────────────────────────────────────────────────

type CreateAssignmentRequest struct {
	Title                string           `json:"title"                    validate:"required,min=2,max=500"`
	Description          *string          `json:"description"              validate:"omitempty,max=10000"`
	Instructions         *string          `json:"instructions"             validate:"omitempty,max=10000"`
	DueDate              *time.Time       `json:"due_date"`
	MaxScore             int              `json:"max_score"                validate:"required,min=1"`
	PassingScore         int              `json:"passing_score"            validate:"required,min=0"`
	SubmissionTypes      []string         `json:"submission_types"         validate:"required,min=1"`
	AllowedFileTypes     []string         `json:"allowed_file_types"       validate:"omitempty"`
	MaxFileSizeMB        int              `json:"max_file_size_mb"         validate:"min=1"`
	MaxFiles             int              `json:"max_files"                validate:"min=1"`
	AllowLateSubmission  bool             `json:"allow_late_submission"`
	LatePenaltyPctPerDay float64          `json:"late_penalty_percent_per_day" validate:"min=0,max=100"`
	Rubric               []RubricCriteria `json:"rubric"                   validate:"omitempty"`
	PeerReviewEnabled    bool             `json:"peer_review_enabled"`
	RequiredToAdvance    bool             `json:"required_to_advance"`
}

type GradeSubmissionRequest struct {
	Score             float64       `json:"score"             validate:"required,min=0"`
	RubricScores      []RubricScore `json:"rubric_scores"     validate:"omitempty"`
	OverallFeedback   string        `json:"overall_feedback"  validate:"required,min=5,max=5000"`
	IsReturnToStudent bool          `json:"is_return_to_student"`
}

// ─── Grading Config ───────────────────────────────────────────────────────────

type UpsertGradingConfigRequest struct {
	GradingScheme       GradingScheme     `json:"grading_scheme"         validate:"required,oneof=percentage points pass_fail letter"`
	GradeWeights        GradeWeights      `json:"grade_weights"          validate:"required"`
	LetterGrades        []LetterGradeRule `json:"letter_grades"         validate:"omitempty"`
	PassingGrade        string            `json:"passing_grade"          validate:"required,max=5"`
	DropLowestQuizCount int               `json:"drop_lowest_quiz_count" validate:"min=0"`
}

// ─── Certificate ──────────────────────────────────────────────────────────────

type IssueCertificateRequest struct {
	OverrideCompletionCheck bool    `json:"override_completion_check"`
	CustomNote              *string `json:"custom_note" validate:"omitempty,max=500"`
}

type CreateCertificateTemplateRequest struct {
	Name         string   `json:"name"          validate:"required,max=255"`
	Description  *string  `json:"description"   validate:"omitempty,max=1000"`
	HTMLTemplate string   `json:"html_template" validate:"required"`
	Variables    []string `json:"variables"     validate:"required"`
	IsDefault    bool     `json:"is_default"`
	Orientation  string   `json:"orientation"   validate:"required,oneof=landscape portrait"`
	PaperSize    string   `json:"paper_size"    validate:"required,oneof=A4 Letter"`
}

// ─── Comment ─────────────────────────────────────────────────────────────────

type CreateCommentRequest struct {
	Content          string   `json:"content"           validate:"required,min=1,max=5000"`
	ParentID         *string  `json:"parent_id"`
	TimestampSeconds *int     `json:"timestamp_seconds" validate:"omitempty,min=0"`
	MentionUserIDs   []string `json:"mention_user_ids"  validate:"omitempty,max=10"`
}

type CreateReplyRequest struct {
	Content        string   `json:"content"         validate:"required,min=1,max=5000"`
	MentionUserIDs []string `json:"mention_user_ids" validate:"omitempty,max=10"`
}

type UpdateCommentRequest struct {
	Content string `json:"content" validate:"required,min=1,max=5000"`
}

type ReportContentRequest struct {
	Reason      ReportReason `json:"reason"      validate:"required"`
	Description *string      `json:"description" validate:"omitempty,max=1000"`
}

// ─── Review ───────────────────────────────────────────────────────────────────

type CreateReviewRequest struct {
	Rating int      `json:"rating" validate:"required,min=1,max=5"`
	Title  *string  `json:"title"  validate:"omitempty,max=255"`
	Body   *string  `json:"body"   validate:"omitempty,max=5000"`
	Pros   []string `json:"pros"   validate:"omitempty,max=5"`
	Cons   []string `json:"cons"   validate:"omitempty,max=5"`
}

type UpdateReviewRequest struct {
	Rating *int     `json:"rating" validate:"omitempty,min=1,max=5"`
	Title  *string  `json:"title"  validate:"omitempty,max=255"`
	Body   *string  `json:"body"   validate:"omitempty,max=5000"`
	Pros   []string `json:"pros"   validate:"omitempty,max=5"`
	Cons   []string `json:"cons"   validate:"omitempty,max=5"`
}

// ─── Bookmark ─────────────────────────────────────────────────────────────────

type CreateBookmarkRequest struct {
	ResourceType ResourceType `json:"resource_type" validate:"required"`
	ResourceID   string       `json:"resource_id"   validate:"required"`
	Note         *string      `json:"note"          validate:"omitempty,max=500"`
}

// ─── Notification ─────────────────────────────────────────────────────────────

type MarkNotificationsReadRequest struct {
	NotificationIDs []string `json:"notification_ids" validate:"omitempty"`
	MarkAll         bool     `json:"mark_all"`
}

type UpdateNotificationPreferencesRequest struct {
	Channels   NotificationChannels `json:"channels"    validate:"required"`
	QuietHours QuietHours           `json:"quiet_hours" validate:"required"`
}

type BroadcastNotificationRequest struct {
	Title      string          `json:"title"       validate:"required,max=255"`
	Body       string          `json:"body"        validate:"required,max=5000"`
	Type       string          `json:"type"        validate:"required"`
	Target     BroadcastTarget `json:"target"      validate:"required"`
	ActionURL  *string         `json:"action_url"`
	Channels   []string        `json:"channels"    validate:"required,min=1"`
	ScheduleAt *time.Time      `json:"schedule_at"`
}

type BroadcastTarget struct {
	Type       string   `json:"type"        validate:"required,oneof=all role package course user_list"`
	Role       *string  `json:"role"`
	PackageIDs []string `json:"package_ids"`
	CourseID   *string  `json:"course_id"`
	UserIDs    []string `json:"user_ids"`
}

// ─── Watch Session ────────────────────────────────────────────────────────────

type StartWatchSessionRequest struct {
	TopicID string   `json:"topic_id"  validate:"required"`
	Quality string   `json:"quality"   validate:"required,oneof=480p 720p 1080p 4k"`
	Device  Platform `json:"device"    validate:"required"`
}

type UpdateWatchSessionRequest struct {
	CurrentPositionSeconds int              `json:"current_position_seconds" validate:"min=0"`
	WatchedSegments        []WatchedSegment `json:"watched_segments"`
	PlaybackSpeed          float64          `json:"playback_speed"           validate:"min=0.25,max=4"`
	IsCompleted            bool             `json:"is_completed"`
}

// ─── Leaderboard ─────────────────────────────────────────────────────────────
// (no request body — query params only)

// ─── Progress Export ─────────────────────────────────────────────────────────

type ExportProgressRequest struct {
	Format        string                `json:"format"         validate:"required,oneof=csv xlsx pdf"`
	IncludeFields []string              `json:"include_fields" validate:"required,min=1"`
	Filters       ExportProgressFilters `json:"filters"`
}

type ExportProgressFilters struct {
	MinProgress  *float64   `json:"min_progress"   validate:"omitempty,min=0,max=100"`
	MaxProgress  *float64   `json:"max_progress"   validate:"omitempty,min=0,max=100"`
	EnrolledFrom *time.Time `json:"enrolled_from"`
	EnrolledTo   *time.Time `json:"enrolled_to"`
}

// ─── Webhook ─────────────────────────────────────────────────────────────────

type CreateWebhookRequest struct {
	Name     string   `json:"name"    validate:"required,max=255"`
	URL      string   `json:"url"     validate:"required,url"`
	Secret   string   `json:"secret"  validate:"required,min=16"`
	Events   []string `json:"events"  validate:"required,min=1"`
	IsActive bool     `json:"is_active"`
}

type UpdateWebhookRequest struct {
	Name     *string  `json:"name"    validate:"omitempty,max=255"`
	URL      *string  `json:"url"     validate:"omitempty,url"`
	Events   []string `json:"events"  validate:"omitempty,min=1"`
	IsActive *bool    `json:"is_active"`
}

// ─── System Settings ─────────────────────────────────────────────────────────

type UpdateSystemSettingRequest struct {
	Value interface{} `json:"value" validate:"required"`
}

// ─── Feature Flag ─────────────────────────────────────────────────────────────

type UpdateFeatureFlagRequest struct {
	IsEnabled       *bool    `json:"is_enabled"`
	RolloutPercent  *int     `json:"rollout_percent"  validate:"omitempty,min=0,max=100"`
	AllowedRoles    []string `json:"allowed_roles"`
	AllowedPackages []string `json:"allowed_packages"`
	AllowedUserIDs  []string `json:"allowed_user_ids"`
}

// ─── Badge ───────────────────────────────────────────────────────────────────

type CreateBadgeRequest struct {
	Name        string        `json:"name"        validate:"required,max=255"`
	Description string        `json:"description" validate:"required,max=1000"`
	IconURL     string        `json:"icon_url"    validate:"required,url"`
	XPReward    int           `json:"xp_reward"   validate:"min=0"`
	Criteria    BadgeCriteria `json:"criteria"   validate:"required"`
	Rarity      BadgeRarity   `json:"rarity"      validate:"required,oneof=common uncommon rare epic legendary"`
	Category    string        `json:"category"    validate:"required,max=50"`
	IsActive    bool          `json:"is_active"`
	SortOrder   int           `json:"sort_order"`
}

// ─── Announcement ─────────────────────────────────────────────────────────────

type CreateAnnouncementRequest struct {
	Title       string     `json:"title"        validate:"required,max=500"`
	Body        string     `json:"body"         validate:"required"`
	Type        string     `json:"type"         validate:"required,oneof=info warning danger announcement"`
	TargetType  string     `json:"target_type"  validate:"required,oneof=all role package course"`
	ActionURL   *string    `json:"action_url"   validate:"omitempty,url"`
	IsActive    bool       `json:"is_active"`
	IsPinned    bool       `json:"is_pinned"`
	PublishedAt *time.Time `json:"published_at"`
	ExpiresAt   *time.Time `json:"expires_at"`
}

// ─── Moderation ───────────────────────────────────────────────────────────────

type ReviewReportRequest struct {
	Action         string  `json:"action"          validate:"required,oneof=dismiss warn_user delete_content ban_user"`
	ResolutionNote string  `json:"resolution_note" validate:"required,max=2000"`
	WarnMessage    *string `json:"warn_message"    validate:"omitempty,max=1000"`
}

// ─── Query Params Helpers (for list endpoints) ────────────────────────────────

type PaginationQuery struct {
	Page    int `query:"page"     validate:"min=1"`
	PerPage int `query:"per_page" validate:"min=1,max=100"`
}

type CourseListQuery struct {
	PaginationQuery
	Search       string      `query:"search"`
	CategoryID   string      `query:"category_id"`
	Level        CourseLevel `query:"level"`
	Language     string      `query:"language"`
	IsFree       *bool       `query:"is_free"`
	SortBy       string      `query:"sort_by"   validate:"omitempty,oneof=newest popular rating price"`
	InstructorID string      `query:"instructor_id"`
	Tag          string      `query:"tag"`
	MinRating    *float64    `query:"min_rating"`
	DurationMin  *int        `query:"duration_min"`
	DurationMax  *int        `query:"duration_max"`
}

type UserListQuery struct {
	PaginationQuery
	Search   string   `query:"search"`
	Role     UserRole `query:"role"`
	Package  string   `query:"package"`
	IsActive *bool    `query:"is_active"`
	IsBanned *bool    `query:"is_banned"`
	SortBy   string   `query:"sort_by"  validate:"omitempty,oneof=created_at name last_login_at"`
	SortDir  string   `query:"sort_dir" validate:"omitempty,oneof=asc desc"`
}

type ActivityLogQuery struct {
	PaginationQuery
	ActionType string `query:"action_type"`
	From       string `query:"from"`
	To         string `query:"to"`
}

type LeaderboardQuery struct {
	Type     string `query:"type"      validate:"omitempty,oneof=xp quiz_score completion streak"`
	Period   string `query:"period"    validate:"omitempty,oneof=all_time monthly weekly"`
	CourseID string `query:"course_id"`
	Limit    int    `query:"limit"     validate:"min=1,max=100"`
}

type AnalyticsQuery struct {
	From        string `query:"from"`
	To          string `query:"to"`
	Granularity string `query:"granularity" validate:"omitempty,oneof=day week month"`
	GroupBy     string `query:"group_by"    validate:"omitempty,oneof=package country coupon"`
}
