package model

import "time"

// =============================================================================
// ASSIGNMENTS — DB MODELS
// =============================================================================

type Assignment struct {
	ID                   string           `db:"id"                       json:"id"`
	TopicID              string           `db:"topic_id"                 json:"topic_id"`
	Title                string           `db:"title"                    json:"title"`
	Description          *string          `db:"description"              json:"description"`
	Instructions         *string          `db:"instructions"             json:"instructions"`
	DueDate              *time.Time       `db:"due_date"                 json:"due_date"`
	MaxScore             int              `db:"max_score"                json:"max_score"`
	PassingScore         int              `db:"passing_score"            json:"passing_score"`
	SubmissionTypes      []string         `db:"-"                        json:"submission_types"` // JSONB
	AllowedFileTypes     []string         `db:"allowed_file_types"       json:"allowed_file_types"`
	MaxFileSizeMB        int              `db:"max_file_size_mb"         json:"max_file_size_mb"`
	MaxFiles             int              `db:"max_files"                json:"max_files"`
	AllowLateSubmission  bool             `db:"allow_late_submission"    json:"allow_late_submission"`
	LatePenaltyPctPerDay float64          `db:"late_penalty_pct_per_day" json:"late_penalty_pct_per_day"`
	Rubric               []RubricCriteria `db:"-"                        json:"rubric"` // JSONB
	PeerReviewEnabled    bool             `db:"peer_review_enabled"      json:"peer_review_enabled"`
	RequiredToAdvance    bool             `db:"required_to_advance"      json:"required_to_advance"`
	IsActive             bool             `db:"is_active"                json:"is_active"`
	TotalSubmissions     int              `db:"total_submissions"        json:"total_submissions"`
	TotalGraded          int              `db:"total_graded"             json:"total_graded"`
	AvgScore             *float64         `db:"avg_score"                json:"avg_score"`
	CreatedAt            time.Time        `db:"created_at"               json:"created_at"`
	UpdatedAt            time.Time        `db:"updated_at"               json:"updated_at"`
}

type AssignmentWithRaw struct {
	Assignment
	SubmissionTypesRaw []byte `db:"submission_types"`
	RubricRaw          []byte `db:"rubric"`
}

// ─── Assignment Submission ────────────────────────────────────────────────────

type AssignmentSubmission struct {
	ID             string           `db:"id"              json:"id"`
	AssignmentID   string           `db:"assignment_id"   json:"assignment_id"`
	UserID         string           `db:"user_id"         json:"user_id"`
	EnrollmentID   *string          `db:"enrollment_id"   json:"enrollment_id"`
	TextResponse   *string          `db:"text_response"   json:"text_response"`
	URL            *string          `db:"url"             json:"url"`
	Status         SubmissionStatus `db:"status"          json:"status"`
	IsLate         bool             `db:"is_late"         json:"is_late"`
	LateHours      int              `db:"late_hours"      json:"late_hours"`
	PenaltyPercent float64          `db:"penalty_percent" json:"penalty_percent"`
	Score          *float64         `db:"score"           json:"score"`
	MaxScore       *int             `db:"max_score"       json:"max_score"`
	FinalScore     *float64         `db:"final_score"     json:"final_score"`
	RubricScores   []RubricScore    `db:"-"               json:"rubric_scores"` // JSONB
	Feedback       *string          `db:"feedback"        json:"feedback"`
	GradedBy       *string          `db:"graded_by"       json:"graded_by"`
	GradedAt       *time.Time       `db:"graded_at"       json:"graded_at"`
	ReturnedAt     *time.Time       `db:"returned_at"     json:"returned_at"`
	SubmittedAt    time.Time        `db:"submitted_at"    json:"submitted_at"`
	UpdatedAt      time.Time        `db:"updated_at"      json:"updated_at"`
}

type AssignmentSubmissionWithRaw struct {
	AssignmentSubmission
	RubricScoresRaw []byte `db:"rubric_scores"`
}

// ─── Assignment Submission File ───────────────────────────────────────────────

type AssignmentSubmissionFile struct {
	ID            string    `db:"id"              json:"id"`
	SubmissionID  string    `db:"submission_id"   json:"submission_id"`
	MediaID       *string   `db:"media_id"        json:"media_id"`
	FileName      string    `db:"file_name"       json:"file_name"`
	FileSizeBytes int64     `db:"file_size_bytes" json:"file_size_bytes"`
	MimeType      *string   `db:"mime_type"       json:"mime_type"`
	URL           string    `db:"url"             json:"url"`
	CreatedAt     time.Time `db:"created_at"      json:"created_at"`
}

// =============================================================================
// GRADING — DB MODELS
// =============================================================================

type CourseGradingConfig struct {
	ID                  string            `db:"id"                     json:"id"`
	CourseID            string            `db:"course_id"              json:"course_id"`
	GradingScheme       GradingScheme     `db:"grading_scheme"         json:"grading_scheme"`
	GradeWeights        GradeWeights      `db:"-"                      json:"grade_weights"` // JSONB
	LetterGrades        []LetterGradeRule `db:"-"                    json:"letter_grades"`   // JSONB
	PassingGrade        string            `db:"passing_grade"          json:"passing_grade"`
	DropLowestQuizCount int               `db:"drop_lowest_quiz_count" json:"drop_lowest_quiz_count"`
	CreatedAt           time.Time         `db:"created_at"             json:"created_at"`
	UpdatedAt           time.Time         `db:"updated_at"             json:"updated_at"`
}

type CourseGradingConfigWithRaw struct {
	CourseGradingConfig
	GradeWeightsRaw []byte `db:"grade_weights"`
	LetterGradesRaw []byte `db:"letter_grades"`
}

// ─── Student Course Grade ─────────────────────────────────────────────────────

type StudentCourseGrade struct {
	ID                 string    `db:"id"                  json:"id"`
	UserID             string    `db:"user_id"             json:"user_id"`
	CourseID           string    `db:"course_id"           json:"course_id"`
	EnrollmentID       string    `db:"enrollment_id"       json:"enrollment_id"`
	OverallScore       float64   `db:"overall_score"       json:"overall_score"`
	LetterGrade        *string   `db:"letter_grade"        json:"letter_grade"`
	GPAEquivalent      *float64  `db:"gpa_equivalent"      json:"gpa_equivalent"`
	Passed             bool      `db:"passed"              json:"passed"`
	QuizScore          float64   `db:"quiz_score"          json:"quiz_score"`
	AssignmentScore    float64   `db:"assignment_score"    json:"assignment_score"`
	ParticipationScore float64   `db:"participation_score" json:"participation_score"`
	FinalExamScore     *float64  `db:"final_exam_score"    json:"final_exam_score"`
	Rank               *int      `db:"rank"                json:"rank"`
	Percentile         *float64  `db:"percentile"          json:"percentile"`
	LastComputedAt     time.Time `db:"last_computed_at"    json:"last_computed_at"`
	CreatedAt          time.Time `db:"created_at"          json:"created_at"`
	UpdatedAt          time.Time `db:"updated_at"          json:"updated_at"`
}

// =============================================================================
// CERTIFICATES — DB MODELS
// =============================================================================

type CertificateTemplate struct {
	ID           string    `db:"id"            json:"id"`
	Name         string    `db:"name"          json:"name"`
	Description  *string   `db:"description"   json:"description"`
	HTMLTemplate string    `db:"html_template" json:"html_template"`
	Variables    []string  `db:"variables"     json:"variables"`
	IsDefault    bool      `db:"is_default"    json:"is_default"`
	Orientation  string    `db:"orientation"   json:"orientation"`
	PaperSize    string    `db:"paper_size"    json:"paper_size"`
	PreviewURL   *string   `db:"preview_url"   json:"preview_url"`
	IsActive     bool      `db:"is_active"     json:"is_active"`
	CreatedBy    string    `db:"created_by"    json:"created_by"`
	CreatedAt    time.Time `db:"created_at"    json:"created_at"`
	UpdatedAt    time.Time `db:"updated_at"    json:"updated_at"`
}

type Certificate struct {
	ID                string     `db:"id"                 json:"id"`
	CertificateNumber string     `db:"certificate_number" json:"certificate_number"`
	UserID            string     `db:"user_id"            json:"user_id"`
	CourseID          string     `db:"course_id"          json:"course_id"`
	EnrollmentID      *string    `db:"enrollment_id"      json:"enrollment_id"`
	TemplateID        *string    `db:"template_id"        json:"template_id"`
	Score             *float64   `db:"score"              json:"score"`
	LetterGrade       *string    `db:"letter_grade"       json:"letter_grade"`
	PDFURL            *string    `db:"pdf_url"            json:"pdf_url"`
	ImageURL          *string    `db:"image_url"          json:"image_url"`
	VerifyURL         *string    `db:"verify_url"         json:"verify_url"`
	IssuedBy          *string    `db:"issued_by"          json:"issued_by"`
	IssuedAt          time.Time  `db:"issued_at"          json:"issued_at"`
	ExpiresAt         *time.Time `db:"expires_at"         json:"expires_at"`
	RevokedAt         *time.Time `db:"revoked_at"         json:"revoked_at"`
	RevokeReason      *string    `db:"revoke_reason"      json:"revoke_reason"`
	CustomNote        *string    `db:"custom_note"        json:"custom_note"`
	Metadata          []byte     `db:"metadata"           json:"-"`
}
