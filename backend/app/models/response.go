package model

import "time"

// =============================================================================
// RESPONSE DTOs — all API response bodies
// =============================================================================

// ─── Base ─────────────────────────────────────────────────────────────────────

type BaseResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
}

type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	Success bool      `json:"success"`
	Error   ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    string        `json:"code"`
	Message string        `json:"message"`
	Details []ErrorDetail `json:"details,omitempty"`
	TraceID string        `json:"trace_id,omitempty"`
}

type Pagination struct {
	Page       int  `json:"page"`
	PerPage    int  `json:"per_page"`
	Total      int  `json:"total"`
	TotalPages int  `json:"total_pages"`
	HasNext    bool `json:"has_next"`
	HasPrev    bool `json:"has_prev"`
}

// DataResponse is a generic single-item response wrapper
type DataResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data"`
}

// ListResponse is a generic paginated list response wrapper
type ListResponse[T any] struct {
	Success bool        `json:"success"`
	Data    ListData[T] `json:"data"`
}

type ListData[T any] struct {
	Items      []T        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

// =============================================================================
// AUTH RESPONSES
// =============================================================================

type TokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

type AuthResponse struct {
	AccessToken  string       `json:"access_token"`
	RefreshToken string       `json:"refresh_token"`
	TokenType    string       `json:"token_type"`
	ExpiresIn    int          `json:"expires_in"`
	User         UserAuthInfo `json:"user"`
}

type UserAuthInfo struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Email       string          `json:"email"`
	AvatarURL   *string         `json:"avatar_url"`
	Role        UserRole        `json:"role"`
	Package     *PackageSummary `json:"package"`
	Permissions []string        `json:"permissions"`
}

type RegisterResponse struct {
	UserID        string    `json:"user_id"`
	Email         string    `json:"email"`
	Name          string    `json:"name"`
	Role          UserRole  `json:"role"`
	EmailVerified bool      `json:"email_verified"`
	CreatedAt     time.Time `json:"created_at"`
}

type SessionInfo struct {
	SessionID    string    `json:"session_id"`
	Device       string    `json:"device"`
	IP           string    `json:"ip"`
	Location     string    `json:"location"`
	CreatedAt    time.Time `json:"created_at"`
	LastActiveAt time.Time `json:"last_active_at"`
	IsCurrent    bool      `json:"is_current"`
}

// =============================================================================
// USER RESPONSES
// =============================================================================

type UserLevelInfo struct {
	Current     int    `json:"current"`
	Name        string `json:"name"`
	XPCurrent   int64  `json:"xp_current"`
	XPNextLevel int64  `json:"xp_next_level"`
	BadgeURL    string `json:"badge_url"`
}

type UserStats struct {
	CoursesEnrolled       int     `json:"courses_enrolled"`
	CoursesCompleted      int     `json:"courses_completed"`
	TotalWatchTimeMinutes float64 `json:"total_watch_time_minutes"`
	QuizzesTaken          int     `json:"quizzes_taken"`
	AvgScore              float64 `json:"avg_score"`
	CertificatesEarned    int     `json:"certificates_earned"`
	StreakDays            int     `json:"streak_days"`
}

type UserProfileResponse struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Email       string          `json:"email"`
	Phone       *string         `json:"phone"`
	AvatarURL   *string         `json:"avatar_url"`
	Bio         *string         `json:"bio"`
	Role        UserRole        `json:"role"`
	Level       UserLevelInfo   `json:"level"`
	Package     *PackageSummary `json:"package"`
	Stats       UserStats       `json:"stats"`
	Preferences UserPreferences `json:"preferences"`
	CreatedAt   time.Time       `json:"created_at"`
	LastLoginAt *time.Time      `json:"last_login_at"`
}

type UserListItem struct {
	ID          string          `json:"id"`
	Name        string          `json:"name"`
	Email       string          `json:"email"`
	AvatarURL   *string         `json:"avatar_url"`
	Role        UserRole        `json:"role"`
	Package     *PackageSummary `json:"package"`
	IsActive    bool            `json:"is_active"`
	IsBanned    bool            `json:"is_banned"`
	CreatedAt   time.Time       `json:"created_at"`
	LastLoginAt *time.Time      `json:"last_login_at"`
}

type UserDetailResponse struct {
	UserListItem
	BanReason   *string    `json:"ban_reason"`
	BannedUntil *time.Time `json:"banned_until"`
	Stats       UserStats  `json:"stats"`
}

type ActivityLogResponse struct {
	ID        int64                  `json:"id"`
	Action    string                 `json:"action"`
	Metadata  map[string]interface{} `json:"metadata"`
	IP        *string                `json:"ip"`
	Timestamp time.Time              `json:"timestamp"`
}

// =============================================================================
// PACKAGE RESPONSES
// =============================================================================

type PackageSummary struct {
	ID        string     `json:"id"`
	Name      string     `json:"name"`
	StartedAt *time.Time `json:"started_at"`
	ExpiresAt *time.Time `json:"expires_at"`
	AutoRenew bool       `json:"auto_renew"`
}

type PackageFeatureItem struct {
	Key      string `json:"key"`
	Label    string `json:"label"`
	Included bool   `json:"included"`
}

type PackageResponse struct {
	ID                    string               `json:"id"`
	Name                  string               `json:"name"`
	Description           *string              `json:"description"`
	PriceMonthly          int64                `json:"price_monthly"`
	PriceYearly           int64                `json:"price_yearly"`
	Currency              string               `json:"currency"`
	DiscountYearlyPercent float64              `json:"discount_yearly_percent"`
	IsPopular             bool                 `json:"is_popular"`
	Features              []PackageFeatureItem `json:"features"`
	Limits                PackageLimits        `json:"limits"`
}

type InvoiceSummary struct {
	InvoiceID string        `json:"invoice_id"`
	Amount    int64         `json:"amount"`
	Status    PaymentStatus `json:"status"`
	PaidAt    *time.Time    `json:"paid_at"`
	PDFURL    *string       `json:"pdf_url"`
}

type SubscriptionResponse struct {
	SubscriptionID    string             `json:"subscription_id"`
	Package           PackageResponse    `json:"package"`
	BillingCycle      BillingCycle       `json:"billing_cycle"`
	Status            SubscriptionStatus `json:"status"`
	StartedAt         *time.Time         `json:"started_at"`
	ExpiresAt         *time.Time         `json:"expires_at"`
	AutoRenew         bool               `json:"auto_renew"`
	NextBillingDate   *time.Time         `json:"next_billing_date"`
	NextBillingAmount int64              `json:"next_billing_amount"`
	Invoices          []InvoiceSummary   `json:"invoices"`
}

type SubscribeResponse struct {
	SubscriptionID string             `json:"subscription_id"`
	PackageID      string             `json:"package_id"`
	BillingCycle   BillingCycle       `json:"billing_cycle"`
	Amount         int64              `json:"amount"`
	DiscountAmount int64              `json:"discount_amount"`
	FinalAmount    int64              `json:"final_amount"`
	Currency       string             `json:"currency"`
	PaymentURL     *string            `json:"payment_url"`
	ExpiresAt      *time.Time         `json:"expires_at"`
	Status         SubscriptionStatus `json:"status"`
}

// =============================================================================
// COURSE RESPONSES
// =============================================================================

type InstructorSummary struct {
	ID            string  `json:"id"`
	Name          string  `json:"name"`
	AvatarURL     *string `json:"avatar_url"`
	Title         *string `json:"title,omitempty"`
	Bio           *string `json:"bio,omitempty"`
	TotalCourses  int     `json:"total_courses,omitempty"`
	TotalStudents int     `json:"total_students,omitempty"`
	RatingAvg     float64 `json:"rating_avg,omitempty"`
}

type CategorySummary struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CourseStats struct {
	TotalSubjects        int     `json:"total_subjects"`
	TotalTopics          int     `json:"total_topics"`
	TotalDurationMinutes int     `json:"total_duration_minutes"`
	TotalStudents        int     `json:"total_students"`
	TotalQuizzes         int     `json:"total_quizzes"`
	TotalAssignments     int     `json:"total_assignments"`
	RatingAvg            float64 `json:"rating_avg"`
	RatingCount          int     `json:"rating_count"`
	CompletionRate       float64 `json:"completion_rate"`
}

type CoursePricing struct {
	IsFree           bool     `json:"is_free"`
	RequiredPackages []string `json:"required_packages"`
}

type CourseListItem struct {
	ID               string            `json:"id"`
	Title            string            `json:"title"`
	Slug             string            `json:"slug"`
	ShortDescription *string           `json:"short_description"`
	ThumbnailURL     *string           `json:"thumbnail_url"`
	PreviewVideoURL  *string           `json:"preview_video_url"`
	Category         CategorySummary   `json:"category"`
	Level            CourseLevel       `json:"level"`
	Language         string            `json:"language"`
	Tags             []string          `json:"tags"`
	Instructor       InstructorSummary `json:"instructor"`
	Stats            CourseStats       `json:"stats"`
	Pricing          CoursePricing     `json:"pricing"`
	IsPublished      bool              `json:"is_published"`
	IsFeatured       bool              `json:"is_featured"`
	IsBestseller     bool              `json:"is_bestseller"`
	PublishedAt      *time.Time        `json:"published_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
}

type EnrollmentSummary struct {
	EnrolledAt      time.Time  `json:"enrolled_at"`
	ProgressPercent float64    `json:"progress_percent"`
	LastAccessedAt  *time.Time `json:"last_accessed_at"`
}

type CourseDetailResponse struct {
	CourseListItem
	Description          *string             `json:"description"`
	WhatYouWillLearn     []string            `json:"what_you_will_learn"`
	Requirements         []string            `json:"requirements"`
	TargetAudience       []string            `json:"target_audience"`
	Subcategory          *CategorySummary    `json:"subcategory"`
	Subjects             []SubjectWithTopics `json:"subjects"`
	CertificateAvailable bool                `json:"certificate_available"`
	IsEnrolled           bool                `json:"is_enrolled"`
	Enrollment           *EnrollmentSummary  `json:"enrollment"`
}

type SubjectWithTopics struct {
	ID                   string                 `json:"id"`
	Title                string                 `json:"title"`
	Order                int                    `json:"order"`
	TotalTopics          int                    `json:"total_topics"`
	TotalDurationMinutes int                    `json:"total_duration_minutes"`
	IsFreePreview        bool                   `json:"is_free_preview"`
	Topics               []TopicSummaryInCourse `json:"topics"`
}

type TopicSummaryInCourse struct {
	ID              string       `json:"id"`
	Title           string       `json:"title"`
	Order           int          `json:"order"`
	DurationMinutes int          `json:"duration_minutes"`
	MaterialType    MaterialType `json:"material_type"`
	IsFreePreview   bool         `json:"is_free_preview"`
	IsLocked        bool         `json:"is_locked"`
}

type EnrollmentResponse struct {
	EnrollmentID string     `json:"enrollment_id"`
	CourseID     string     `json:"course_id"`
	EnrolledAt   time.Time  `json:"enrolled_at"`
	AccessUntil  *time.Time `json:"access_until"`
}

type MyEnrollmentItem struct {
	EnrollmentID      string         `json:"enrollment_id"`
	Course            CourseListItem `json:"course"`
	ProgressPercent   float64        `json:"progress_percent"`
	LastAccessedTopic *TopicRef      `json:"last_accessed_topic"`
	EnrolledAt        time.Time      `json:"enrolled_at"`
	LastAccessedAt    *time.Time     `json:"last_accessed_at"`
	CompletedAt       *time.Time     `json:"completed_at"`
	CertificateID     *string        `json:"certificate_id"`
}

type TopicRef struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	SubjectTitle string `json:"subject_title"`
}

type CourseStudentItem struct {
	User       UserListItem       `json:"user"`
	Enrollment EnrollmentSummary  `json:"enrollment"`
	Stats      StudentCourseStats `json:"stats"`
}

type StudentCourseStats struct {
	TopicsCompleted      int     `json:"topics_completed"`
	QuizzesTaken         int     `json:"quizzes_taken"`
	AvgQuizScore         float64 `json:"avg_quiz_score"`
	WatchTimeMinutes     float64 `json:"watch_time_minutes"`
	AssignmentsSubmitted int     `json:"assignments_submitted"`
}

type CourseStudentsSummary struct {
	TotalStudents  int     `json:"total_students"`
	AvgProgress    float64 `json:"avg_progress"`
	CompletionRate float64 `json:"completion_rate"`
}

type CategoryResponse struct {
	ID            string             `json:"id"`
	Name          string             `json:"name"`
	Slug          string             `json:"slug"`
	Description   *string            `json:"description"`
	IconURL       *string            `json:"icon_url"`
	SortOrder     int                `json:"sort_order"`
	TotalCourses  int                `json:"total_courses"`
	Subcategories []CategoryResponse `json:"subcategories,omitempty"`
}

// =============================================================================
// REVIEW RESPONSES
// =============================================================================

type ReviewResponse struct {
	ID                 string    `json:"id"`
	Rating             int       `json:"rating"`
	Title              *string   `json:"title"`
	Body               *string   `json:"body"`
	Pros               []string  `json:"pros"`
	Cons               []string  `json:"cons"`
	User               UserRef   `json:"user"`
	IsVerifiedPurchase bool      `json:"is_verified_purchase"`
	HelpfulCount       int       `json:"helpful_count"`
	IsLikedByMe        bool      `json:"is_liked_by_me"`
	InstructorResponse *string   `json:"instructor_response"`
	CreatedAt          time.Time `json:"created_at"`
}

type UserRef struct {
	ID        string   `json:"id"`
	Name      string   `json:"name"`
	AvatarURL *string  `json:"avatar_url"`
	Role      UserRole `json:"role"`
}

// =============================================================================
// TOPIC / MATERIAL RESPONSES
// =============================================================================

type TopicContentResponse struct {
	ID          string                      `json:"id"`
	Title       string                      `json:"title"`
	Description *string                     `json:"description"`
	Subject     SubjectRef                  `json:"subject"`
	Materials   []MaterialResponse          `json:"materials"`
	Quizzes     []QuizSummaryForTopic       `json:"quizzes"`
	Assignments []AssignmentSummaryForTopic `json:"assignments"`
	Progress    TopicProgressSummary        `json:"progress"`
	Navigation  TopicNavigation             `json:"navigation"`
}

type SubjectRef struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	CourseID string `json:"course_id"`
}

type MaterialResponse struct {
	ID       string                 `json:"id"`
	Type     MaterialType           `json:"type"`
	Order    int                    `json:"order"`
	Video    *VideoMaterialResponse `json:"video,omitempty"`
	Article  *ArticleResponse       `json:"article,omitempty"`
	PDF      *PDFResponse           `json:"pdf,omitempty"`
	Image    *ImageResponse         `json:"image,omitempty"`
	External *ExternalLinkResponse  `json:"external,omitempty"`
}

type VideoMaterialResponse struct {
	ID               string               `json:"id"`
	Title            string               `json:"title"`
	DurationSeconds  int                  `json:"duration_seconds"`
	Qualities        map[string]string    `json:"qualities"` // quality -> URL
	ThumbnailURL     *string              `json:"thumbnail_url"`
	Subtitles        []VideoSubtitleEntry `json:"subtitles"`
	HasTranscript    bool                 `json:"has_transcript"`
	Chapters         []VideoChapter       `json:"chapters"`
	AllowedQualities []string             `json:"allowed_qualities"`
}

type ArticleResponse struct {
	Content            string `json:"content"`
	ReadingTimeMinutes int    `json:"reading_time_minutes"`
}

type PDFResponse struct {
	Title          string `json:"title"`
	URL            string `json:"url"`
	SizeBytes      int64  `json:"size_bytes"`
	Pages          *int   `json:"pages"`
	IsDownloadable bool   `json:"is_downloadable"`
}

type ImageResponse struct {
	URL    string `json:"url"`
	Width  *int   `json:"width"`
	Height *int   `json:"height"`
}

type ExternalLinkResponse struct {
	URL   string  `json:"url"`
	Label *string `json:"label"`
}

type QuizSummaryForTopic struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	QuestionCount    int      `json:"question_count"`
	TimeLimitMinutes int      `json:"time_limit_minutes"`
	PassingScore     int      `json:"passing_score"`
	MaxAttempts      int      `json:"max_attempts"`
	MyBestScore      *float64 `json:"my_best_score"`
	AttemptsUsed     int      `json:"attempts_used"`
}

type AssignmentSummaryForTopic struct {
	ID          string     `json:"id"`
	Title       string     `json:"title"`
	MaxScore    int        `json:"max_score"`
	DueDate     *time.Time `json:"due_date"`
	IsSubmitted bool       `json:"is_submitted"`
	MyScore     *float64   `json:"my_score"`
}

type TopicProgressSummary struct {
	IsCompleted         bool    `json:"is_completed"`
	VideoWatchPercent   float64 `json:"video_watch_percent"`
	ArticleRead         bool    `json:"article_read"`
	QuizPassed          bool    `json:"quiz_passed"`
	AssignmentSubmitted bool    `json:"assignment_submitted"`
}

type TopicNavRef struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

type TopicNavigation struct {
	PrevTopic *TopicNavRef `json:"prev_topic"`
	NextTopic *TopicNavRef `json:"next_topic"`
}

// =============================================================================
// VIDEO RESPONSES
// =============================================================================

type VideoStatusResponse struct {
	VideoID               string      `json:"video_id"`
	Status                VideoStatus `json:"status"`
	ProgressPercent       int         `json:"progress_percent"`
	QualitiesReady        []string    `json:"qualities_ready"`
	QualitiesPending      []string    `json:"qualities_pending"`
	EstimatedCompletionAt *time.Time  `json:"estimated_completion_at"`
	Error                 *string     `json:"error"`
}

type VideoDetailResponse struct {
	ID              string                   `json:"id"`
	Title           string                   `json:"title"`
	Description     *string                  `json:"description"`
	DurationSeconds int                      `json:"duration_seconds"`
	FileSizeBytes   int64                    `json:"file_size_bytes"`
	Status          VideoStatus              `json:"status"`
	ThumbnailURL    *string                  `json:"thumbnail_url"`
	Qualities       map[string]*VideoQuality `json:"qualities"`
	Subtitles       []VideoSubtitleEntry     `json:"subtitles"`
	Transcript      VideoTranscriptInfo      `json:"transcript"`
	Chapters        []VideoChapter           `json:"chapters"`
	Stats           VideoStats               `json:"stats"`
	CreatedAt       time.Time                `json:"created_at"`
}

type VideoTranscriptInfo struct {
	Available bool    `json:"available"`
	URL       *string `json:"url"`
}

type VideoStats struct {
	TotalViews      int64   `json:"total_views"`
	AvgWatchPercent float64 `json:"avg_watch_percent"`
	CompletionRate  float64 `json:"completion_rate"`
}

type WatchSessionResponse struct {
	SessionID             string    `json:"session_id"`
	StartedAt             time.Time `json:"started_at"`
	ResumePositionSeconds int       `json:"resume_position_seconds"`
}

type VideoUploadInitResponse struct {
	UploadID       string            `json:"upload_id"`
	ChunkSizeBytes int64             `json:"chunk_size_bytes"`
	UploadURLs     map[string]string `json:"upload_urls"` // part_number -> presigned URL
}

// =============================================================================
// QUIZ RESPONSES
// =============================================================================

type AttemptStartResponse struct {
	AttemptID        string               `json:"attempt_id"`
	QuizID           string               `json:"quiz_id"`
	AttemptNumber    int                  `json:"attempt_number"`
	StartedAt        time.Time            `json:"started_at"`
	ExpiresAt        *time.Time           `json:"expires_at"`
	TimeLimitSeconds int                  `json:"time_limit_seconds"`
	Questions        []QuestionForStudent `json:"questions"`
	TotalQuestions   int                  `json:"total_questions"`
	TotalPoints      int                  `json:"total_points"`
}

type AnswerResult struct {
	QuestionID       string       `json:"question_id"`
	QuestionText     string       `json:"question_text"`
	Type             QuestionType `json:"type"`
	YourAnswer       interface{}  `json:"your_answer"`
	CorrectAnswer    interface{}  `json:"correct_answer,omitempty"` // nil if not shown
	IsCorrect        *bool        `json:"is_correct"`
	PointsEarned     float64      `json:"points_earned"`
	MaxPoints        float64      `json:"max_points"`
	Explanation      *string      `json:"explanation,omitempty"`
	TimeSpentSeconds *int         `json:"time_spent_seconds"`
	Feedback         *string      `json:"feedback,omitempty"`
}

type DifficultyBreakdown struct {
	Correct int     `json:"correct"`
	Total   int     `json:"total"`
	Points  float64 `json:"points"`
}

type AttemptBreakdown struct {
	Easy   DifficultyBreakdown `json:"easy"`
	Medium DifficultyBreakdown `json:"medium"`
	Hard   DifficultyBreakdown `json:"hard"`
}

type BadgeEarned struct {
	BadgeID     string `json:"badge_id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	IconURL     string `json:"icon_url"`
	Rarity      string `json:"rarity"`
}

type AttemptResultResponse struct {
	AttemptID        string           `json:"attempt_id"`
	QuizID           string           `json:"quiz_id"`
	QuizTitle        string           `json:"quiz_title"`
	AttemptNumber    int              `json:"attempt_number"`
	Status           AttemptStatus    `json:"status"`
	Score            float64          `json:"score"`
	MaxScore         float64          `json:"max_score"`
	Percentage       float64          `json:"percentage"`
	PassingScore     int              `json:"passing_score"`
	Passed           *bool            `json:"passed"`
	TimeSpentSeconds *int             `json:"time_spent_seconds"`
	SubmittedAt      *time.Time       `json:"submitted_at"`
	GradingStatus    GradingStatus    `json:"grading_status"`
	Results          []AnswerResult   `json:"results,omitempty"`
	Breakdown        AttemptBreakdown `json:"breakdown"`
	XPEarned         int              `json:"xp_earned"`
	BadgesEarned     []BadgeEarned    `json:"badges_earned"`
}

type QuizAttemptHistoryItem struct {
	AttemptID        string     `json:"attempt_id"`
	AttemptNumber    int        `json:"attempt_number"`
	Score            *float64   `json:"score"`
	Percentage       *float64   `json:"percentage"`
	Passed           *bool      `json:"passed"`
	TimeSpentSeconds *int       `json:"time_spent_seconds"`
	SubmittedAt      *time.Time `json:"submitted_at"`
}

type MyQuizAttemptsResponse struct {
	Quiz              QuizSummaryForTopic      `json:"quiz"`
	Attempts          []QuizAttemptHistoryItem `json:"attempts"`
	BestScore         *float64                 `json:"best_score"`
	AttemptsUsed      int                      `json:"attempts_used"`
	AttemptsRemaining int                      `json:"attempts_remaining"`
}

type QuestionAnalytics struct {
	QuestionID            string   `json:"question_id"`
	QuestionText          string   `json:"question_text"`
	CorrectRate           float64  `json:"correct_rate"`
	AvgTimeSeconds        float64  `json:"avg_time_seconds"`
	MostChosenWrongOption *string  `json:"most_chosen_wrong_option"`
	DiscriminationIndex   *float64 `json:"discrimination_index"`
}

type QuizAnalyticsResponse struct {
	QuizID             string              `json:"quiz_id"`
	TotalAttempts      int                 `json:"total_attempts"`
	UniqueStudents     int                 `json:"unique_students"`
	AvgScore           float64             `json:"avg_score"`
	AvgTimeSeconds     float64             `json:"avg_time_seconds"`
	PassRate           float64             `json:"pass_rate"`
	ScoreDistribution  map[string]int      `json:"score_distribution"`
	QuestionAnalytics  []QuestionAnalytics `json:"question_analytics"`
	DifficultyAccuracy map[string]float64  `json:"difficulty_accuracy"`
}

// =============================================================================
// ASSIGNMENT RESPONSES
// =============================================================================

type SubmissionFile struct {
	MediaID   *string `json:"media_id"`
	Name      string  `json:"name"`
	SizeBytes int64   `json:"size_bytes"`
	URL       string  `json:"url"`
}

type SubmissionResponse struct {
	SubmissionID   string           `json:"submission_id"`
	AssignmentID   string           `json:"assignment_id"`
	Status         SubmissionStatus `json:"status"`
	SubmittedAt    time.Time        `json:"submitted_at"`
	LateByHours    *int             `json:"late_by_hours"`
	PenaltyPercent float64          `json:"penalty_percent"`
	Files          []SubmissionFile `json:"files"`
}

type SubmissionListItem struct {
	SubmissionID string           `json:"submission_id"`
	Student      UserRef          `json:"student"`
	Status       SubmissionStatus `json:"status"`
	SubmittedAt  time.Time        `json:"submitted_at"`
	IsLate       bool             `json:"is_late"`
	Grade        *GradeInfo       `json:"grade"`
}

type GradeInfo struct {
	Score    float64 `json:"score"`
	MaxScore int     `json:"max_score"`
	Passed   bool    `json:"passed"`
}

type SubmissionListSummary struct {
	Total    int     `json:"total"`
	Graded   int     `json:"graded"`
	Ungraded int     `json:"ungraded"`
	Missing  int     `json:"missing"`
	AvgScore float64 `json:"avg_score"`
}

type GradeSubmissionResponse struct {
	SubmissionID string        `json:"submission_id"`
	Score        float64       `json:"score"`
	MaxScore     int           `json:"max_score"`
	Percentage   float64       `json:"percentage"`
	Passed       bool          `json:"passed"`
	Feedback     string        `json:"feedback"`
	RubricScores []RubricScore `json:"rubric_scores"`
	GradedBy     string        `json:"graded_by"`
	GradedAt     time.Time     `json:"graded_at"`
}

// =============================================================================
// PROGRESS RESPONSES
// =============================================================================

type TopicProgressDetail struct {
	ID                   string     `json:"id"`
	Title                string     `json:"title"`
	IsCompleted          bool       `json:"is_completed"`
	CompletedAt          *time.Time `json:"completed_at"`
	VideoProgressPercent float64    `json:"video_progress_percent"`
	QuizPassed           bool       `json:"quiz_passed"`
	QuizBestScore        *float64   `json:"quiz_best_score"`
	AssignmentSubmitted  bool       `json:"assignment_submitted"`
}

type SubjectProgressDetail struct {
	ID              string                `json:"id"`
	Title           string                `json:"title"`
	ProgressPercent float64               `json:"progress_percent"`
	IsCompleted     bool                  `json:"is_completed"`
	CompletedAt     *time.Time            `json:"completed_at"`
	Topics          []TopicProgressDetail `json:"topics"`
}

type QuizProgressSummary struct {
	TotalQuizzes int     `json:"total_quizzes"`
	Attempted    int     `json:"attempted"`
	Passed       int     `json:"passed"`
	Failed       int     `json:"failed"`
	AvgScore     float64 `json:"avg_score"`
}

type AssignmentProgressSummary struct {
	Total     int     `json:"total"`
	Submitted int     `json:"submitted"`
	Graded    int     `json:"graded"`
	AvgScore  float64 `json:"avg_score"`
}

type CourseProgressResponse struct {
	CourseID                string                    `json:"course_id"`
	CourseTitle             string                    `json:"course_title"`
	OverallProgressPercent  float64                   `json:"overall_progress_percent"`
	StartedAt               *time.Time                `json:"started_at"`
	EstimatedCompletionDate *time.Time                `json:"estimated_completion_date"`
	LastAccessedAt          *time.Time                `json:"last_accessed_at"`
	TotalWatchTimeMinutes   float64                   `json:"total_watch_time_minutes"`
	IsCompleted             bool                      `json:"is_completed"`
	CompletedAt             *time.Time                `json:"completed_at"`
	Subjects                []SubjectProgressDetail   `json:"subjects"`
	QuizSummary             QuizProgressSummary       `json:"quiz_summary"`
	AssignmentSummary       AssignmentProgressSummary `json:"assignment_summary"`
}

type TopicCompleteResponse struct {
	TopicID               string        `json:"topic_id"`
	IsCompleted           bool          `json:"is_completed"`
	CompletedAt           time.Time     `json:"completed_at"`
	CourseProgressPercent float64       `json:"course_progress_percent"`
	XPEarned              int           `json:"xp_earned"`
	BadgesEarned          []BadgeEarned `json:"badges_earned"`
	NextTopic             *TopicNavRef  `json:"next_topic"`
}

type LearningOverviewResponse struct {
	TotalCoursesEnrolled      int            `json:"total_courses_enrolled"`
	TotalCoursesCompleted     int            `json:"total_courses_completed"`
	TotalTopicsCompleted      int            `json:"total_topics_completed"`
	TotalWatchTimeMinutes     float64        `json:"total_watch_time_minutes"`
	TotalQuizzesTaken         int            `json:"total_quizzes_taken"`
	TotalQuizzesPassed        int            `json:"total_quizzes_passed"`
	AvgQuizScore              float64        `json:"avg_quiz_score"`
	TotalAssignmentsSubmitted int            `json:"total_assignments_submitted"`
	TotalCertificates         int            `json:"total_certificates"`
	CurrentStreakDays         int            `json:"current_streak_days"`
	LongestStreakDays         int            `json:"longest_streak_days"`
	LearningThisWeekMinutes   float64        `json:"learning_this_week_minutes"`
	LearningGoalWeeklyMinutes float64        `json:"learning_goal_weekly_minutes"`
	WeeklyProgressPercent     float64        `json:"weekly_progress_percent"`
	RecentActivity            []ActivityItem `json:"recent_activity"`
	Level                     LevelProgress  `json:"level"`
}

type ActivityItem struct {
	Type        string    `json:"type"`
	Description string    `json:"description"`
	Timestamp   time.Time `json:"timestamp"`
}

type LevelProgress struct {
	Current         int     `json:"current"`
	XP              int64   `json:"xp"`
	XPNext          int64   `json:"xp_next"`
	ProgressPercent float64 `json:"progress_percent"`
}

// =============================================================================
// GRADING RESPONSES
// =============================================================================

type QuizGradeItem struct {
	QuizID    string  `json:"quiz_id"`
	Title     string  `json:"title"`
	BestScore float64 `json:"best_score"`
	Attempts  int     `json:"attempts"`
}

type AssignmentGradeItem struct {
	AssignmentID string  `json:"assignment_id"`
	Title        string  `json:"title"`
	Score        float64 `json:"score"`
	MaxScore     int     `json:"max_score"`
}

type GradeBreakdown struct {
	Quizzes       GradeComponent  `json:"quizzes"`
	Assignments   GradeComponent  `json:"assignments"`
	Participation GradeComponent  `json:"participation"`
	FinalExam     *GradeComponent `json:"final_exam"`
}

type GradeComponent struct {
	Weight        float64 `json:"weight"`
	AvgScore      float64 `json:"avg_score"`
	WeightedScore float64 `json:"weighted_score"`
}

type StudentGradeRanking struct {
	Rank          int     `json:"rank"`
	Percentile    float64 `json:"percentile"`
	TotalStudents int     `json:"total_students"`
}

type StudentGradeResponse struct {
	UserID        string              `json:"user_id"`
	CourseID      string              `json:"course_id"`
	OverallScore  float64             `json:"overall_score"`
	LetterGrade   *string             `json:"letter_grade"`
	GPAEquivalent *float64            `json:"gpa_equivalent"`
	Passed        bool                `json:"passed"`
	Breakdown     GradeBreakdown      `json:"breakdown"`
	Ranking       StudentGradeRanking `json:"ranking"`
}

type GradeDistribution struct {
	Grade   string  `json:"grade"`
	Count   int     `json:"count"`
	Percent float64 `json:"percent"`
}

type ClassGradeSummary struct {
	AvgScore          float64             `json:"avg_score"`
	MedianScore       float64             `json:"median_score"`
	HighestScore      float64             `json:"highest_score"`
	LowestScore       float64             `json:"lowest_score"`
	StdDeviation      float64             `json:"std_deviation"`
	PassRate          float64             `json:"pass_rate"`
	GradeDistribution []GradeDistribution `json:"grade_distribution"`
}

// =============================================================================
// CERTIFICATE RESPONSES
// =============================================================================

type CertificateResponse struct {
	CertificateID     string    `json:"certificate_id"`
	CertificateNumber string    `json:"certificate_number"`
	UserName          string    `json:"user_name"`
	CourseTitle       string    `json:"course_title"`
	InstructorName    string    `json:"instructor_name"`
	IssuedAt          time.Time `json:"issued_at"`
	PDFURL            *string   `json:"pdf_url"`
	ImageURL          *string   `json:"image_url"`
	VerifyURL         *string   `json:"verify_url"`
	LinkedInShareURL  string    `json:"linkedin_share_url"`
	Score             *float64  `json:"score"`
	Grade             *string   `json:"grade"`
}

type MyCertificateItem struct {
	CertificateID     string         `json:"certificate_id"`
	CertificateNumber string         `json:"certificate_number"`
	Course            CourseListItem `json:"course"`
	IssuedAt          time.Time      `json:"issued_at"`
	Score             *float64       `json:"score"`
	Grade             *string        `json:"grade"`
	PDFURL            *string        `json:"pdf_url"`
	VerifyURL         *string        `json:"verify_url"`
}

type VerifyCertificateResponse struct {
	IsValid           bool       `json:"is_valid"`
	CertificateNumber string     `json:"certificate_number"`
	HolderName        string     `json:"holder_name"`
	CourseTitle       string     `json:"course_title"`
	Issuer            string     `json:"issuer"`
	IssuedAt          time.Time  `json:"issued_at"`
	ExpiredAt         *time.Time `json:"expired_at"`
	IsRevoked         bool       `json:"is_revoked"`
}

// =============================================================================
// COMMENT RESPONSES
// =============================================================================

type CommentResponse struct {
	ID                   string            `json:"id"`
	TopicID              string            `json:"topic_id"`
	Content              string            `json:"content"`
	User                 UserRef           `json:"user"`
	ParentID             *string           `json:"parent_id"`
	Replies              []CommentResponse `json:"replies,omitempty"`
	ReplyCount           int               `json:"reply_count"`
	LikeCount            int               `json:"like_count"`
	IsLikedByMe          bool              `json:"is_liked_by_me"`
	IsPinned             bool              `json:"is_pinned"`
	IsInstructorResponse bool              `json:"is_instructor_response"`
	IsReported           bool              `json:"is_reported"`
	TimestampSeconds     *int              `json:"timestamp_seconds"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}

// =============================================================================
// LEADERBOARD RESPONSES
// =============================================================================

type MyLeaderboardRank struct {
	Rank       int     `json:"rank"`
	Score      int64   `json:"score"`
	Percentile float64 `json:"percentile"`
}

type LeaderboardUser struct {
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	AvatarURL *string `json:"avatar_url"`
	Level     int     `json:"level"`
	BadgeURL  *string `json:"badge_url"`
}

type LeaderboardItem struct {
	Rank  int             `json:"rank"`
	User  LeaderboardUser `json:"user"`
	Score int64           `json:"score"`
	IsMe  bool            `json:"is_me"`
}

type LeaderboardResponse struct {
	Type      string            `json:"type"`
	Period    string            `json:"period"`
	UpdatedAt time.Time         `json:"updated_at"`
	MyRank    MyLeaderboardRank `json:"my_rank"`
	Items     []LeaderboardItem `json:"items"`
}

// =============================================================================
// NOTIFICATION RESPONSES
// =============================================================================

type NotificationResponse struct {
	ID        string      `json:"id"`
	Type      string      `json:"type"`
	Title     string      `json:"title"`
	Body      string      `json:"body"`
	Data      interface{} `json:"data"`
	ActionURL *string     `json:"action_url"`
	IsRead    bool        `json:"is_read"`
	CreatedAt time.Time   `json:"created_at"`
}

type NotificationListResponse struct {
	UnreadCount int                    `json:"unread_count"`
	Items       []NotificationResponse `json:"items"`
	Pagination  Pagination             `json:"pagination"`
}

// =============================================================================
// XP RESPONSES
// =============================================================================

type XPHistoryItem struct {
	XP          int       `json:"xp"`
	Source      string    `json:"source"`
	Description string    `json:"description"`
	EarnedAt    time.Time `json:"earned_at"`
}

type XPHistoryResponse struct {
	TotalXP      int64           `json:"total_xp"`
	CurrentLevel int             `json:"current_level"`
	NextLevelXP  int64           `json:"next_level_xp"`
	History      []XPHistoryItem `json:"history"`
}

// =============================================================================
// ANALYTICS RESPONSES
// =============================================================================

type UsersAnalytics struct {
	Total            int     `json:"total"`
	NewThisPeriod    int     `json:"new_this_period"`
	ActiveThisPeriod int     `json:"active_this_period"`
	ChurnCount       int     `json:"churn_count"`
	GrowthPercent    float64 `json:"growth_percent"`
}

type SubscriptionsAnalytics struct {
	TotalActive      int            `json:"total_active"`
	NewThisPeriod    int            `json:"new_this_period"`
	MRR              int64          `json:"mrr"`
	ARR              int64          `json:"arr"`
	MRRGrowthPercent float64        `json:"mrr_growth_percent"`
	ByPackage        map[string]int `json:"by_package"`
}

type RevenueAnalytics struct {
	TotalThisPeriod int64            `json:"total_this_period"`
	Currency        string           `json:"currency"`
	ByPackage       map[string]int64 `json:"by_package"`
}

type ContentAnalytics struct {
	TotalCourses               int     `json:"total_courses"`
	TotalEnrollmentsThisPeriod int     `json:"total_enrollments_this_period"`
	TotalCompletionsThisPeriod int     `json:"total_completions_this_period"`
	TotalVideoHoursWatched     float64 `json:"total_video_hours_watched"`
	TotalQuizAttempts          int     `json:"total_quiz_attempts"`
}

type EngagementAnalytics struct {
	AvgDailyActiveUsers       int     `json:"avg_daily_active_users"`
	AvgSessionDurationMinutes float64 `json:"avg_session_duration_minutes"`
	AvgCoursesPerStudent      float64 `json:"avg_courses_per_student"`
	CompletionRate            float64 `json:"completion_rate"`
}

type PlatformOverviewResponse struct {
	Period        map[string]string      `json:"period"`
	Users         UsersAnalytics         `json:"users"`
	Subscriptions SubscriptionsAnalytics `json:"subscriptions"`
	Revenue       RevenueAnalytics       `json:"revenue"`
	Content       ContentAnalytics       `json:"content"`
	Engagement    EngagementAnalytics    `json:"engagement"`
}

type RevenueChartItem struct {
	Date          string `json:"date"`
	Revenue       int64  `json:"revenue"`
	Subscriptions int    `json:"subscriptions"`
}

type CountryRevenue struct {
	Country string  `json:"country"`
	Revenue int64   `json:"revenue"`
	Percent float64 `json:"percent"`
}

type RevenueAnalyticsResponse struct {
	Chart               []RevenueChartItem `json:"chart"`
	Total               int64              `json:"total"`
	Currency            string             `json:"currency"`
	TopRevenueCountries []CountryRevenue   `json:"top_revenue_countries"`
	ChurnRate           float64            `json:"churn_rate"`
	LTVAvg              int64              `json:"ltv_avg"`
}

type DropOffItem struct {
	TopicID                  string  `json:"topic_id"`
	TopicTitle               string  `json:"topic_title"`
	SubjectTitle             string  `json:"subject_title"`
	DropOffCount             int     `json:"drop_off_count"`
	DropOffPercent           float64 `json:"drop_off_percent"`
	AvgWatchPercentAtDropout float64 `json:"avg_watch_percent_at_dropout"`
}

type ContentEngagementItem struct {
	TopicID              string  `json:"topic_id"`
	Title                string  `json:"title"`
	Type                 string  `json:"type"`
	Views                int     `json:"views"`
	AvgCompletionPercent float64 `json:"avg_completion_percent"`
	Comments             int     `json:"comments"`
	Likes                int     `json:"likes"`
}

type HeatmapItem struct {
	DayOfWeek     int `json:"day_of_week"`
	Hour          int `json:"hour"`
	ActivityCount int `json:"activity_count"`
}

type CourseAnalyticsResponse struct {
	Overview               map[string]interface{}   `json:"overview"`
	EnrollmentTrend        []map[string]interface{} `json:"enrollment_trend"`
	DropOffAnalysis        []DropOffItem            `json:"drop_off_analysis"`
	ContentEngagement      []ContentEngagementItem  `json:"content_engagement"`
	StudentActivityHeatmap []HeatmapItem            `json:"student_activity_heatmap"`
}

type SkillItem struct {
	Skill           string  `json:"skill"`
	ProgressPercent float64 `json:"progress_percent"`
}

type RecommendedTopic struct {
	TopicID     string `json:"topic_id"`
	Title       string `json:"title"`
	CourseTitle string `json:"course_title"`
	Reason      string `json:"reason"`
}

type StudentAnalyticsResponse struct {
	LearningStreak    map[string]interface{}   `json:"learning_streak"`
	WeeklyHours       []map[string]interface{} `json:"weekly_hours"`
	LearningByDay     map[string]float64       `json:"learning_by_day"`
	SkillMap          []SkillItem              `json:"skill_map"`
	Strengths         []string                 `json:"strengths"`
	AreasToImprove    []string                 `json:"areas_to_improve"`
	RecommendedTopics []RecommendedTopic       `json:"recommended_topics"`
}

// =============================================================================
// DASHBOARD RESPONSES
// =============================================================================

type LearningGoal struct {
	WeeklyTargetMinutes float64 `json:"weekly_target_minutes"`
	CompletedMinutes    float64 `json:"completed_minutes"`
	Percent             float64 `json:"percent"`
	DaysRemainingInWeek int     `json:"days_remaining_in_week"`
}

type ContinueLearningItem struct {
	CourseID        string       `json:"course_id"`
	CourseTitle     string       `json:"course_title"`
	ThumbnailURL    *string      `json:"thumbnail_url"`
	LastTopic       LastTopicRef `json:"last_topic"`
	ProgressPercent float64      `json:"progress_percent"`
}

type LastTopicRef struct {
	ID              string `json:"id"`
	Title           string `json:"title"`
	DurationMinutes int    `json:"duration_minutes"`
	ResumeSeconds   int    `json:"resume_seconds"`
}

type UpcomingDeadline struct {
	Type          string    `json:"type"`
	Title         string    `json:"title"`
	CourseTitle   string    `json:"course_title"`
	DueDate       time.Time `json:"due_date"`
	DaysRemaining int       `json:"days_remaining"`
}

type StudentDashboardResponse struct {
	WelcomeMessage     string                 `json:"welcome_message"`
	Streak             map[string]interface{} `json:"streak"`
	LearningGoal       LearningGoal           `json:"learning_goal"`
	ContinueLearning   []ContinueLearningItem `json:"continue_learning"`
	UpcomingDeadlines  []UpcomingDeadline     `json:"upcoming_deadlines"`
	RecentAchievements []BadgeEarned          `json:"recent_achievements"`
	RecommendedCourses []CourseListItem       `json:"recommended_courses"`
	Announcements      []AnnouncementResponse `json:"announcements"`
	Level              LevelProgress          `json:"level"`
}

type AnnouncementResponse struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Body      string    `json:"body"`
	Type      string    `json:"type"`
	ActionURL *string   `json:"action_url"`
	CreatedAt time.Time `json:"created_at"`
}

type AdminQuickStats struct {
	TotalUsers       int   `json:"total_users"`
	NewUsersToday    int   `json:"new_users_today"`
	ActiveUsersToday int   `json:"active_users_today"`
	TotalCourses     int   `json:"total_courses"`
	RevenueToday     int64 `json:"revenue_today"`
	RevenueThisMonth int64 `json:"revenue_this_month"`
	PendingReviews   int   `json:"pending_reviews"`
	PendingGrades    int   `json:"pending_grades"`
}

type AdminAlert struct {
	Type      string `json:"type"`
	Message   string `json:"message"`
	ActionURL string `json:"action_url"`
}

type AdminDashboardResponse struct {
	QuickStats             AdminQuickStats          `json:"quick_stats"`
	RecentSignups          []UserListItem           `json:"recent_signups"`
	TopCoursesThisWeek     []CourseListItem         `json:"top_courses_this_week"`
	RevenueChart           []map[string]interface{} `json:"revenue_chart"`
	PackageDistribution    map[string]int           `json:"package_distribution"`
	Alerts                 []AdminAlert             `json:"alerts"`
	ContentModerationQueue map[string]int           `json:"content_moderation_queue"`
}

// =============================================================================
// SEARCH RESPONSES
// =============================================================================

type SearchResponse struct {
	Query        string                           `json:"query"`
	TotalResults int                              `json:"total_results"`
	Courses      SearchSection[CourseListItem]    `json:"courses"`
	Topics       SearchSection[TopicRef]          `json:"topics"`
	Instructors  SearchSection[InstructorSummary] `json:"instructors"`
	Suggestions  []string                         `json:"suggestions"`
}

type SearchSection[T any] struct {
	Total int `json:"total"`
	Items []T `json:"items"`
}

// =============================================================================
// WEBHOOK RESPONSES
// =============================================================================

type WebhookResponse struct {
	ID              string     `json:"id"`
	Name            string     `json:"name"`
	URL             string     `json:"url"`
	Events          []string   `json:"events"`
	IsActive        bool       `json:"is_active"`
	TotalDeliveries int        `json:"total_deliveries"`
	SuccessCount    int        `json:"success_count"`
	FailureCount    int        `json:"failure_count"`
	LastTriggeredAt *time.Time `json:"last_triggered_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type WebhookDeliveryResponse struct {
	ID           string        `json:"id"`
	Event        string        `json:"event"`
	Status       WebhookStatus `json:"status"`
	HTTPStatus   *int          `json:"http_status"`
	AttemptCount int           `json:"attempt_count"`
	DurationMS   *int          `json:"duration_ms"`
	ErrorMessage *string       `json:"error_message"`
	TriggeredAt  time.Time     `json:"triggered_at"`
	CompletedAt  *time.Time    `json:"completed_at"`
}

// =============================================================================
// MODERATION RESPONSES
// =============================================================================

type ReportResponse struct {
	ReportID    string       `json:"report_id"`
	Type        ResourceType `json:"type"`
	Status      ReportStatus `json:"status"`
	Reason      ReportReason `json:"reason"`
	Description *string      `json:"description"`
	ReportedBy  UserRef      `json:"reported_by"`
	Content     interface{}  `json:"content"` // dynamic — depends on type
	CreatedAt   time.Time    `json:"created_at"`
}

type MediaStorageStats struct {
	TotalStorageBytes  int64            `json:"total_storage_bytes"`
	UsedStorageBytes   int64            `json:"used_storage_bytes"`
	UsagePercent       float64          `json:"usage_percent"`
	Breakdown          map[string]int64 `json:"breakdown"`
	TotalFiles         int              `json:"total_files"`
	MonthlyUploadBytes int64            `json:"monthly_upload_bytes"`
}

// ExportJobResponse is used for async export status
type ExportJobResponse struct {
	JobID                string     `json:"job_id"`
	Status               string     `json:"status"`
	EstimatedTimeSeconds int        `json:"estimated_time_seconds"`
	DownloadURL          *string    `json:"download_url"`
	ExpiresAt            *time.Time `json:"expires_at"`
}
