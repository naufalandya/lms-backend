package model

// =============================================================================
// ENUMS — mirroring PostgreSQL ENUM types
// =============================================================================

type UserRole string

const (
	UserRoleSuperAdmin UserRole = "super_admin"
	UserRoleAdmin      UserRole = "admin"
	UserRoleInstructor UserRole = "instructor"
	UserRoleModerator  UserRole = "moderator"
	UserRoleStudent    UserRole = "student"
)

func (r UserRole) IsValid() bool {
	switch r {
	case UserRoleSuperAdmin, UserRoleAdmin, UserRoleInstructor, UserRoleModerator, UserRoleStudent:
		return true
	}
	return false
}

// ─────────────────────────────────────────────────────────────────────────────

type CourseLevel string

const (
	CourseLevelBeginner     CourseLevel = "beginner"
	CourseLevelIntermediate CourseLevel = "intermediate"
	CourseLevelAdvanced     CourseLevel = "advanced"
	CourseLevelAll          CourseLevel = "all"
)

// ─────────────────────────────────────────────────────────────────────────────

type CourseStatus string

const (
	CourseStatusDraft             CourseStatus = "draft"
	CourseStatusPendingReview     CourseStatus = "pending_review"
	CourseStatusRevisionRequested CourseStatus = "revision_requested"
	CourseStatusPublished         CourseStatus = "published"
	CourseStatusArchived          CourseStatus = "archived"
	CourseStatusSuspended         CourseStatus = "suspended"
)

// ─────────────────────────────────────────────────────────────────────────────

type MaterialType string

const (
	MaterialTypeVideo        MaterialType = "video"
	MaterialTypeArticle      MaterialType = "article"
	MaterialTypePDF          MaterialType = "pdf"
	MaterialTypeImage        MaterialType = "image"
	MaterialTypeAudio        MaterialType = "audio"
	MaterialTypeMixed        MaterialType = "mixed"
	MaterialTypeExternalLink MaterialType = "external_link"
)

// ─────────────────────────────────────────────────────────────────────────────

type VideoStatus string

const (
	VideoStatusUploading  VideoStatus = "uploading"
	VideoStatusProcessing VideoStatus = "processing"
	VideoStatusReady      VideoStatus = "ready"
	VideoStatusFailed     VideoStatus = "failed"
	VideoStatusDeleted    VideoStatus = "deleted"
)

// ─────────────────────────────────────────────────────────────────────────────

type SubscriptionStatus string

const (
	SubscriptionStatusPendingPayment SubscriptionStatus = "pending_payment"
	SubscriptionStatusActive         SubscriptionStatus = "active"
	SubscriptionStatusPastDue        SubscriptionStatus = "past_due"
	SubscriptionStatusCancelled      SubscriptionStatus = "cancelled"
	SubscriptionStatusExpired        SubscriptionStatus = "expired"
	SubscriptionStatusTrial          SubscriptionStatus = "trial"
)

// ─────────────────────────────────────────────────────────────────────────────

type BillingCycle string

const (
	BillingCycleMonthly  BillingCycle = "monthly"
	BillingCycleYearly   BillingCycle = "yearly"
	BillingCycleLifetime BillingCycle = "lifetime"
	BillingCycleTrial    BillingCycle = "trial"
)

// ─────────────────────────────────────────────────────────────────────────────

type PaymentStatus string

const (
	PaymentStatusPending       PaymentStatus = "pending"
	PaymentStatusPaid          PaymentStatus = "paid"
	PaymentStatusFailed        PaymentStatus = "failed"
	PaymentStatusRefunded      PaymentStatus = "refunded"
	PaymentStatusPartialRefund PaymentStatus = "partial_refund"
	PaymentStatusDisputed      PaymentStatus = "disputed"
)

// ─────────────────────────────────────────────────────────────────────────────

type QuestionType string

const (
	QuestionTypeMultipleChoice QuestionType = "multiple_choice"
	QuestionTypeMultiSelect    QuestionType = "multi_select"
	QuestionTypeTrueFalse      QuestionType = "true_false"
	QuestionTypeShortAnswer    QuestionType = "short_answer"
	QuestionTypeEssay          QuestionType = "essay"
	QuestionTypeFillBlank      QuestionType = "fill_blank"
	QuestionTypeMatching       QuestionType = "matching"
	QuestionTypeOrdering       QuestionType = "ordering"
)

// ─────────────────────────────────────────────────────────────────────────────

type Difficulty string

const (
	DifficultyEasy   Difficulty = "easy"
	DifficultyMedium Difficulty = "medium"
	DifficultyHard   Difficulty = "hard"
)

// ─────────────────────────────────────────────────────────────────────────────

type AttemptStatus string

const (
	AttemptStatusInProgress AttemptStatus = "in_progress"
	AttemptStatusSubmitted  AttemptStatus = "submitted"
	AttemptStatusGrading    AttemptStatus = "grading"
	AttemptStatusGraded     AttemptStatus = "graded"
	AttemptStatusExpired    AttemptStatus = "expired"
	AttemptStatusAbandoned  AttemptStatus = "abandoned"
)

// ─────────────────────────────────────────────────────────────────────────────

type GradingStatus string

const (
	GradingStatusAutoGraded     GradingStatus = "auto_graded"
	GradingStatusPendingManual  GradingStatus = "pending_manual"
	GradingStatusManuallyGraded GradingStatus = "manually_graded"
)

// ─────────────────────────────────────────────────────────────────────────────

type SubmissionStatus string

const (
	SubmissionStatusDraft     SubmissionStatus = "draft"
	SubmissionStatusSubmitted SubmissionStatus = "submitted"
	SubmissionStatusLate      SubmissionStatus = "late"
	SubmissionStatusGraded    SubmissionStatus = "graded"
	SubmissionStatusReturned  SubmissionStatus = "returned"
	SubmissionStatusMissing   SubmissionStatus = "missing"
)

// ─────────────────────────────────────────────────────────────────────────────

type NotificationChannel string

const (
	NotificationChannelInApp NotificationChannel = "in_app"
	NotificationChannelEmail NotificationChannel = "email"
	NotificationChannelPush  NotificationChannel = "push"
)

// ─────────────────────────────────────────────────────────────────────────────

type ReportStatus string

const (
	ReportStatusPending     ReportStatus = "pending"
	ReportStatusUnderReview ReportStatus = "under_review"
	ReportStatusResolved    ReportStatus = "resolved"
	ReportStatusDismissed   ReportStatus = "dismissed"
)

type ReportReason string

const (
	ReportReasonSpam           ReportReason = "spam"
	ReportReasonHateSpeech     ReportReason = "hate_speech"
	ReportReasonOffTopic       ReportReason = "off_topic"
	ReportReasonInappropriate  ReportReason = "inappropriate"
	ReportReasonMisinformation ReportReason = "misinformation"
	ReportReasonCopyright      ReportReason = "copyright"
	ReportReasonHarassment     ReportReason = "harassment"
	ReportReasonOther          ReportReason = "other"
)

// ─────────────────────────────────────────────────────────────────────────────

type CouponType string

const (
	CouponTypePercentage CouponType = "percentage"
	CouponTypeFixed      CouponType = "fixed"
)

// ─────────────────────────────────────────────────────────────────────────────

type MediaType string

const (
	MediaTypeImage   MediaType = "image"
	MediaTypePDF     MediaType = "pdf"
	MediaTypeDOCX    MediaType = "docx"
	MediaTypeXLSX    MediaType = "xlsx"
	MediaTypePPTX    MediaType = "pptx"
	MediaTypeAudio   MediaType = "audio"
	MediaTypeArchive MediaType = "archive"
	MediaTypeOther   MediaType = "other"
)

// ─────────────────────────────────────────────────────────────────────────────

type ResourceType string

const (
	ResourceTypeCourse     ResourceType = "course"
	ResourceTypeTopic      ResourceType = "topic"
	ResourceTypeMaterial   ResourceType = "material"
	ResourceTypeVideo      ResourceType = "video"
	ResourceTypeComment    ResourceType = "comment"
	ResourceTypeReview     ResourceType = "review"
	ResourceTypeQuiz       ResourceType = "quiz"
	ResourceTypeAssignment ResourceType = "assignment"
	ResourceTypeUser       ResourceType = "user"
)

// ─────────────────────────────────────────────────────────────────────────────

type ShowAnswerPolicy string

const (
	ShowAnswerAfterSubmission ShowAnswerPolicy = "after_submission"
	ShowAnswerAfterPassing    ShowAnswerPolicy = "after_passing"
	ShowAnswerNever           ShowAnswerPolicy = "never"
)

// ─────────────────────────────────────────────────────────────────────────────

type GradingScheme string

const (
	GradingSchemePercentage GradingScheme = "percentage"
	GradingSchemePoints     GradingScheme = "points"
	GradingSchemePassFail   GradingScheme = "pass_fail"
	GradingSchemeLetter     GradingScheme = "letter"
)

// ─────────────────────────────────────────────────────────────────────────────

type BadgeRarity string

const (
	BadgeRarityCommon    BadgeRarity = "common"
	BadgeRarityUncommon  BadgeRarity = "uncommon"
	BadgeRarityRare      BadgeRarity = "rare"
	BadgeRarityEpic      BadgeRarity = "epic"
	BadgeRarityLegendary BadgeRarity = "legendary"
)

// ─────────────────────────────────────────────────────────────────────────────

type WebhookStatus string

const (
	WebhookStatusSuccess  WebhookStatus = "success"
	WebhookStatusFailed   WebhookStatus = "failed"
	WebhookStatusPending  WebhookStatus = "pending"
	WebhookStatusRetrying WebhookStatus = "retrying"
)

// ─────────────────────────────────────────────────────────────────────────────

type Platform string

const (
	PlatformWeb     Platform = "web"
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
	PlatformDesktop Platform = "desktop"
)

// ─────────────────────────────────────────────────────────────────────────────
// XP source constants (for xp_history.source)
// ─────────────────────────────────────────────────────────────────────────────

const (
	XPSourceTopicCompleted   = "topic_completed"
	XPSourceQuizPassed       = "quiz_passed"
	XPSourceCourseCompleted  = "course_completed"
	XPSourceAssignmentSubmit = "assignment_submitted"
	XPSourceAssignmentPassed = "assignment_passed"
	XPSourceDailyStreak      = "daily_streak"
	XPSourceCommentPosted    = "comment_posted"
	XPSourceReviewPosted     = "review_posted"
	XPSourceBadgeEarned      = "badge_earned"
	XPSourceFirstLogin       = "first_login"
)
