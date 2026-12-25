package model

import "time"

// =============================================================================
// COURSE CONTENT — DB MODELS
// =============================================================================

// ─── Category ─────────────────────────────────────────────────────────────────

type Category struct {
	ID          string    `db:"id"          json:"id"`
	Name        string    `db:"name"        json:"name"`
	Slug        string    `db:"slug"        json:"slug"`
	Description *string   `db:"description" json:"description"`
	IconURL     *string   `db:"icon_url"    json:"icon_url"`
	ParentID    *string   `db:"parent_id"   json:"parent_id"`
	SortOrder   int       `db:"sort_order"  json:"sort_order"`
	IsActive    bool      `db:"is_active"   json:"is_active"`
	CreatedAt   time.Time `db:"created_at"  json:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"  json:"updated_at"`
}

// ─── Course ──────────────────────────────────────────────────────────────────

type Course struct {
	ID                   string       `db:"id"                     json:"id"`
	Title                string       `db:"title"                  json:"title"`
	Slug                 string       `db:"slug"                   json:"slug"`
	Description          *string      `db:"description"            json:"description"`
	ShortDescription     *string      `db:"short_description"      json:"short_description"`
	ThumbnailURL         *string      `db:"thumbnail_url"          json:"thumbnail_url"`
	PreviewVideoID       *string      `db:"preview_video_id"       json:"preview_video_id"`
	CategoryID           string       `db:"category_id"            json:"category_id"`
	SubcategoryID        *string      `db:"subcategory_id"         json:"subcategory_id"`
	InstructorID         string       `db:"instructor_id"          json:"instructor_id"`
	Level                CourseLevel  `db:"level"                  json:"level"`
	Language             string       `db:"language"               json:"language"`
	Tags                 []string     `db:"tags"                   json:"tags"`
	WhatYouWillLearn     []string     `db:"-"                      json:"what_you_will_learn"` // JSONB
	Requirements         []string     `db:"-"                      json:"requirements"`        // JSONB
	TargetAudience       []string     `db:"-"                      json:"target_audience"`     // JSONB
	RequiredPackages     []string     `db:"required_packages"      json:"required_packages"`
	IsFree               bool         `db:"is_free"                json:"is_free"`
	Status               CourseStatus `db:"status"                 json:"status"`
	IsPublished          bool         `db:"is_published"           json:"is_published"`
	IsFeatured           bool         `db:"is_featured"            json:"is_featured"`
	IsBestseller         bool         `db:"is_bestseller"          json:"is_bestseller"`
	CertificateAvailable bool         `db:"certificate_available"  json:"certificate_available"`
	// Denormalized stats
	TotalSubjects        int        `db:"total_subjects"         json:"total_subjects"`
	TotalTopics          int        `db:"total_topics"           json:"total_topics"`
	TotalDurationMinutes int        `db:"total_duration_minutes" json:"total_duration_minutes"`
	TotalStudents        int        `db:"total_students"         json:"total_students"`
	TotalQuizzes         int        `db:"total_quizzes"          json:"total_quizzes"`
	TotalAssignments     int        `db:"total_assignments"      json:"total_assignments"`
	RatingAvg            float64    `db:"rating_avg"             json:"rating_avg"`
	RatingCount          int        `db:"rating_count"           json:"rating_count"`
	CompletionRate       float64    `db:"completion_rate"        json:"completion_rate"`
	ReviewNote           *string    `db:"review_note"            json:"review_note,omitempty"`
	ReviewedBy           *string    `db:"reviewed_by"            json:"reviewed_by,omitempty"`
	ReviewedAt           *time.Time `db:"reviewed_at"            json:"reviewed_at,omitempty"`
	PublishedAt          *time.Time `db:"published_at"           json:"published_at"`
	ArchivedAt           *time.Time `db:"archived_at"            json:"archived_at,omitempty"`
	CreatedAt            time.Time  `db:"created_at"             json:"created_at"`
	UpdatedAt            time.Time  `db:"updated_at"             json:"updated_at"`
	DeletedAt            *time.Time `db:"deleted_at"             json:"deleted_at,omitempty"`
}

type CourseWithRaw struct {
	Course
	WhatYouWillLearnRaw []byte `db:"what_you_will_learn"`
	RequirementsRaw     []byte `db:"requirements"`
	TargetAudienceRaw   []byte `db:"target_audience"`
}

// ─── Subject ─────────────────────────────────────────────────────────────────

type Subject struct {
	ID                   string    `db:"id"                     json:"id"`
	CourseID             string    `db:"course_id"              json:"course_id"`
	Title                string    `db:"title"                  json:"title"`
	Description          *string   `db:"description"            json:"description"`
	SortOrder            int       `db:"sort_order"             json:"sort_order"`
	IsFreePreview        bool      `db:"is_free_preview"        json:"is_free_preview"`
	TotalTopics          int       `db:"total_topics"           json:"total_topics"`
	TotalDurationMinutes int       `db:"total_duration_minutes" json:"total_duration_minutes"`
	CreatedAt            time.Time `db:"created_at"             json:"created_at"`
	UpdatedAt            time.Time `db:"updated_at"             json:"updated_at"`
}

// ─── Topic ────────────────────────────────────────────────────────────────────

type Topic struct {
	ID                       string       `db:"id"                          json:"id"`
	SubjectID                string       `db:"subject_id"                  json:"subject_id"`
	Title                    string       `db:"title"                       json:"title"`
	Description              *string      `db:"description"                 json:"description"`
	SortOrder                int          `db:"sort_order"                  json:"sort_order"`
	MaterialType             MaterialType `db:"material_type"               json:"material_type"`
	IsFreePreview            bool         `db:"is_free_preview"             json:"is_free_preview"`
	IsMandatory              bool         `db:"is_mandatory"                json:"is_mandatory"`
	EstimatedDurationMinutes int          `db:"estimated_duration_minutes"  json:"estimated_duration_minutes"`
	QuizCount                int          `db:"quiz_count"                  json:"quiz_count"`
	AssignmentCount          int          `db:"assignment_count"            json:"assignment_count"`
	CreatedAt                time.Time    `db:"created_at"                  json:"created_at"`
	UpdatedAt                time.Time    `db:"updated_at"                  json:"updated_at"`
}

// ─── Material ────────────────────────────────────────────────────────────────

type Material struct {
	ID                        string       `db:"id"                            json:"id"`
	TopicID                   string       `db:"topic_id"                      json:"topic_id"`
	Type                      MaterialType `db:"type"                          json:"type"`
	SortOrder                 int          `db:"sort_order"                    json:"sort_order"`
	VideoID                   *string      `db:"video_id"                      json:"video_id"`
	ArticleContent            *string      `db:"article_content"               json:"article_content"`
	ArticleReadingTimeMinutes *int         `db:"article_reading_time_minutes"  json:"article_reading_time_minutes"`
	MediaID                   *string      `db:"media_id"                      json:"media_id"`
	ExternalURL               *string      `db:"external_url"                  json:"external_url"`
	ExternalLabel             *string      `db:"external_label"                json:"external_label"`
	Title                     *string      `db:"title"                         json:"title"`
	Description               *string      `db:"description"                   json:"description"`
	IsDownloadable            bool         `db:"is_downloadable"               json:"is_downloadable"`
	CreatedAt                 time.Time    `db:"created_at"                    json:"created_at"`
	UpdatedAt                 time.Time    `db:"updated_at"                    json:"updated_at"`
}

// ─── Media ───────────────────────────────────────────────────────────────────

type Media struct {
	ID              string        `db:"id"               json:"id"`
	UploaderID      string        `db:"uploader_id"      json:"uploader_id"`
	Type            MediaType     `db:"type"             json:"type"`
	OriginalName    string        `db:"original_name"    json:"original_name"`
	Title           *string       `db:"title"            json:"title"`
	MimeType        string        `db:"mime_type"        json:"mime_type"`
	SizeBytes       int64         `db:"size_bytes"       json:"size_bytes"`
	OriginalURL     string        `db:"original_url"     json:"original_url"`
	Variants        MediaVariants `db:"-"             json:"variants"` // JSONB
	Width           *int          `db:"width"            json:"width"`
	Height          *int          `db:"height"           json:"height"`
	Pages           *int          `db:"pages"            json:"pages"`
	DurationSeconds *int          `db:"duration_seconds" json:"duration_seconds"`
	IsDownloadable  bool          `db:"is_downloadable"  json:"is_downloadable"`
	ContextType     *string       `db:"context_type"     json:"context_type"`
	ContextID       *string       `db:"context_id"       json:"context_id"`
	StorageProvider string        `db:"storage_provider" json:"storage_provider"`
	StorageKey      *string       `db:"storage_key"      json:"-"`
	IsDeleted       bool          `db:"is_deleted"       json:"is_deleted"`
	CreatedAt       time.Time     `db:"created_at"       json:"created_at"`
	UpdatedAt       time.Time     `db:"updated_at"       json:"updated_at"`
}

type MediaWithRaw struct {
	Media
	VariantsRaw []byte `db:"variants"`
}

// ─── Video ───────────────────────────────────────────────────────────────────

type Video struct {
	ID                        string               `db:"id"                            json:"id"`
	Title                     string               `db:"title"                         json:"title"`
	Description               *string              `db:"description"                   json:"description"`
	UploaderID                string               `db:"uploader_id"                   json:"uploader_id"`
	Status                    VideoStatus          `db:"status"                        json:"status"`
	DurationSeconds           int                  `db:"duration_seconds"              json:"duration_seconds"`
	FileSizeBytes             int64                `db:"file_size_bytes"               json:"file_size_bytes"`
	OriginalURL               *string              `db:"original_url"                  json:"original_url"`
	Qualities                 VideoQualities       `db:"-"                          json:"qualities"` // JSONB
	ThumbnailURL              *string              `db:"thumbnail_url"                 json:"thumbnail_url"`
	Chapters                  []VideoChapter       `db:"-"                          json:"chapters"` // JSONB
	Subtitles                 []VideoSubtitleEntry `db:"-"                   json:"subtitles"`       // JSONB
	TranscriptURL             *string              `db:"transcript_url"                json:"transcript_url"`
	HasTranscript             bool                 `db:"has_transcript"                json:"has_transcript"`
	ProcessingJobID           *string              `db:"processing_job_id"             json:"processing_job_id"`
	ProcessingProgressPercent int                  `db:"processing_progress_percent"   json:"processing_progress_percent"`
	ProcessingError           *string              `db:"processing_error"              json:"processing_error"`
	TotalViews                int64                `db:"total_views"                   json:"total_views"`
	AvgWatchPercent           float64              `db:"avg_watch_percent"             json:"avg_watch_percent"`
	CompletionRate            float64              `db:"completion_rate"               json:"completion_rate"`
	StorageProvider           string               `db:"storage_provider"              json:"storage_provider"`
	CDNURL                    *string              `db:"cdn_url"                       json:"cdn_url"`
	CreatedAt                 time.Time            `db:"created_at"                    json:"created_at"`
	UpdatedAt                 time.Time            `db:"updated_at"                    json:"updated_at"`
}

type VideoWithRaw struct {
	Video
	QualitiesRaw []byte `db:"qualities"`
	ChaptersRaw  []byte `db:"chapters"`
	SubtitlesRaw []byte `db:"subtitles"`
}

// ─── Video Subtitle ───────────────────────────────────────────────────────────

type VideoSubtitle struct {
	ID        string    `db:"id"         json:"id"`
	VideoID   string    `db:"video_id"   json:"video_id"`
	Language  string    `db:"language"   json:"language"`
	Label     string    `db:"label"      json:"label"`
	URL       string    `db:"url"        json:"url"`
	Format    string    `db:"format"     json:"format"`
	IsAuto    bool      `db:"is_auto"    json:"is_auto"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

// ─── Video Upload Part ────────────────────────────────────────────────────────

type VideoUploadPart struct {
	ID          string    `db:"id"           json:"id"`
	UploadID    string    `db:"upload_id"    json:"upload_id"`
	VideoID     *string   `db:"video_id"     json:"video_id"`
	UserID      string    `db:"user_id"      json:"user_id"`
	TopicID     *string   `db:"topic_id"     json:"topic_id"`
	FileName    *string   `db:"file_name"    json:"file_name"`
	FileSize    *int64    `db:"file_size"    json:"file_size"`
	MimeType    *string   `db:"mime_type"    json:"mime_type"`
	TotalChunks *int      `db:"total_chunks" json:"total_chunks"`
	Parts       []byte    `db:"parts"        json:"-"` // JSONB raw
	Status      string    `db:"status"       json:"status"`
	ExpiresAt   time.Time `db:"expires_at"   json:"expires_at"`
	CreatedAt   time.Time `db:"created_at"   json:"created_at"`
}
