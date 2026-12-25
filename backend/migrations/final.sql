-- =============================================================================
-- ENTERPRISE LMS — COMPLETE POSTGRESQL SCHEMA  (REORDERED + FIXED)
-- Version: 1.1.1
-- Compatible: PostgreSQL 14+
-- =============================================================================
-- FIXES vs v1.1.0:
--   ORDER 1 – topics: was defined before subjects/courses (forward ref)
--   ORDER 2 – subjects: was defined before courses (forward ref)
--   ORDER 3 – video_upload_parts: was defined before topics (forward ref)
--   ORDER 4 – subscriptions/coupon_usages: reordered so FK chain is intact
--   All 14 original bug-fixes from v1.1.0 are preserved.
-- =============================================================================

-- =============================================================================
-- SECTION 0: EXTENSIONS
-- =============================================================================

CREATE EXTENSION IF NOT EXISTS "pgcrypto";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";
CREATE EXTENSION IF NOT EXISTS "unaccent";
CREATE EXTENSION IF NOT EXISTS "btree_gin";

-- =============================================================================
-- SECTION 1: HELPER FUNCTIONS
-- (PL/pgSQL bodies are validated at call-time, not definition-time,
--  so referencing tables that don't exist yet is safe here.)
-- =============================================================================

-- Auto-update updated_at column
CREATE OR REPLACE FUNCTION fn_set_updated_at()
RETURNS TRIGGER AS $$
BEGIN
  NEW.updated_at = NOW();
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Generate ULID-like prefixed ID
CREATE OR REPLACE FUNCTION fn_generate_id(prefix TEXT)
RETURNS TEXT AS $$
BEGIN
  RETURN prefix || '_' || LOWER(REPLACE(gen_random_uuid()::TEXT, '-', ''));
END;
$$ LANGUAGE plpgsql;

-- Recalculate course enrollment progress
CREATE OR REPLACE FUNCTION fn_recalculate_enrollment_progress(p_user_id TEXT, p_course_id TEXT)
RETURNS VOID AS $$
DECLARE
  v_total_mandatory     INT;
  v_completed_mandatory INT;
  v_percent             NUMERIC(5,2);
BEGIN
  SELECT
    COUNT(*) FILTER (WHERE t.is_mandatory = TRUE),
    COUNT(*) FILTER (WHERE t.is_mandatory = TRUE AND tp.is_completed = TRUE)
  INTO v_total_mandatory, v_completed_mandatory
  FROM subjects s
  JOIN topics t ON t.subject_id = s.id
  LEFT JOIN topic_progress tp ON tp.topic_id = t.id AND tp.user_id = p_user_id
  WHERE s.course_id = p_course_id;

  IF v_total_mandatory = 0 THEN
    v_percent := 0;
  ELSE
    v_percent := ROUND((v_completed_mandatory::NUMERIC / v_total_mandatory::NUMERIC) * 100, 2);
  END IF;

  UPDATE enrollments
  SET
    progress_percent = v_percent,
    completed_at     = CASE WHEN v_percent >= 100 THEN COALESCE(completed_at, NOW()) ELSE NULL END,
    last_accessed_at = NOW(),
    updated_at       = NOW()
  WHERE user_id = p_user_id AND course_id = p_course_id;
END;
$$ LANGUAGE plpgsql;

-- Award XP and update user level
CREATE OR REPLACE FUNCTION fn_award_xp(
  p_user_id     TEXT,
  p_xp          INT,
  p_source      TEXT,
  p_description TEXT,
  p_ref_id      TEXT DEFAULT NULL
)
RETURNS VOID AS $$
DECLARE
  v_new_xp    BIGINT;
  v_new_level INT;
BEGIN
  INSERT INTO xp_history (id, user_id, xp, source, description, ref_id, earned_at)
  VALUES (fn_generate_id('xph'), p_user_id, p_xp, p_source, p_description, p_ref_id, NOW());

  UPDATE users SET xp = xp + p_xp WHERE id = p_user_id
  RETURNING xp INTO v_new_xp;

  SELECT level_number INTO v_new_level
  FROM user_levels
  WHERE xp_required <= v_new_xp
  ORDER BY xp_required DESC
  LIMIT 1;

  UPDATE users SET level = COALESCE(v_new_level, 1) WHERE id = p_user_id;
END;
$$ LANGUAGE plpgsql;

-- FIX BUG 14: RETURN COALESCE(NEW, OLD) so DELETE triggers don't return NULL
CREATE OR REPLACE FUNCTION fn_update_comment_reply_count()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'INSERT' AND NEW.parent_id IS NOT NULL THEN
    UPDATE comments SET reply_count = reply_count + 1 WHERE id = NEW.parent_id;
  ELSIF TG_OP = 'DELETE' AND OLD.parent_id IS NOT NULL THEN
    UPDATE comments SET reply_count = GREATEST(reply_count - 1, 0) WHERE id = OLD.parent_id;
  END IF;
  RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- FIX BUG 14: same fix for like count trigger
CREATE OR REPLACE FUNCTION fn_update_like_count()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    IF NEW.resource_type = 'comment' THEN
      UPDATE comments SET like_count = like_count + 1 WHERE id = NEW.resource_id;
    ELSIF NEW.resource_type = 'review' THEN
      UPDATE reviews SET helpful_count = helpful_count + 1 WHERE id = NEW.resource_id;
    END IF;
  ELSIF TG_OP = 'DELETE' THEN
    IF OLD.resource_type = 'comment' THEN
      UPDATE comments SET like_count = GREATEST(like_count - 1, 0) WHERE id = OLD.resource_id;
    ELSIF OLD.resource_type = 'review' THEN
      UPDATE reviews SET helpful_count = GREATEST(helpful_count - 1, 0) WHERE id = OLD.resource_id;
    END IF;
  END IF;
  RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- SECTION 2: ENUMS / DOMAIN TYPES
-- =============================================================================

CREATE TYPE user_role_enum AS ENUM (
  'super_admin', 'admin', 'instructor', 'moderator', 'student'
);

CREATE TYPE course_level_enum AS ENUM (
  'beginner', 'intermediate', 'advanced', 'all'
);

CREATE TYPE course_status_enum AS ENUM (
  'draft', 'pending_review', 'revision_requested', 'published', 'archived', 'suspended'
);

CREATE TYPE material_type_enum AS ENUM (
  'video', 'article', 'pdf', 'image', 'audio', 'mixed', 'external_link'
);

CREATE TYPE video_status_enum AS ENUM (
  'uploading', 'processing', 'ready', 'failed', 'deleted'
);

CREATE TYPE subscription_status_enum AS ENUM (
  'pending_payment', 'active', 'past_due', 'cancelled', 'expired', 'trial'
);

CREATE TYPE billing_cycle_enum AS ENUM (
  'monthly', 'yearly', 'lifetime', 'trial'
);

CREATE TYPE payment_status_enum AS ENUM (
  'pending', 'paid', 'failed', 'refunded', 'partial_refund', 'disputed'
);

CREATE TYPE question_type_enum AS ENUM (
  'multiple_choice', 'multi_select', 'true_false',
  'short_answer', 'essay', 'fill_blank', 'matching', 'ordering'
);

CREATE TYPE difficulty_enum AS ENUM (
  'easy', 'medium', 'hard'
);

CREATE TYPE attempt_status_enum AS ENUM (
  'in_progress', 'submitted', 'grading', 'graded', 'expired', 'abandoned'
);

CREATE TYPE grading_status_enum AS ENUM (
  'auto_graded', 'pending_manual', 'manually_graded'
);

CREATE TYPE submission_status_enum AS ENUM (
  'draft', 'submitted', 'late', 'graded', 'returned', 'missing'
);

CREATE TYPE notification_channel_enum AS ENUM (
  'in_app', 'email', 'push'
);

CREATE TYPE report_status_enum AS ENUM (
  'pending', 'under_review', 'resolved', 'dismissed'
);

CREATE TYPE report_reason_enum AS ENUM (
  'spam', 'hate_speech', 'off_topic', 'inappropriate', 'misinformation',
  'copyright', 'harassment', 'other'
);

CREATE TYPE coupon_type_enum AS ENUM (
  'percentage', 'fixed'
);

CREATE TYPE media_type_enum AS ENUM (
  'image', 'pdf', 'docx', 'xlsx', 'pptx', 'audio', 'archive', 'other'
);

CREATE TYPE resource_type_enum AS ENUM (
  'course', 'topic', 'material', 'video', 'comment', 'review',
  'quiz', 'assignment', 'user'
);

CREATE TYPE show_answer_enum AS ENUM (
  'after_submission', 'after_passing', 'never'
);

CREATE TYPE grading_scheme_enum AS ENUM (
  'percentage', 'points', 'pass_fail', 'letter'
);

CREATE TYPE badge_rarity_enum AS ENUM (
  'common', 'uncommon', 'rare', 'epic', 'legendary'
);

CREATE TYPE webhook_status_enum AS ENUM (
  'success', 'failed', 'pending', 'retrying'
);

CREATE TYPE platform_enum AS ENUM (
  'web', 'ios', 'android', 'desktop'
);

-- =============================================================================
-- SECTION 3: REFERENCE / LOOKUP TABLES
-- =============================================================================

CREATE TABLE user_levels (
  level_number INT          PRIMARY KEY,
  name         VARCHAR(100) NOT NULL,
  xp_required  BIGINT       NOT NULL DEFAULT 0,
  badge_url    TEXT,
  perks        JSONB        NOT NULL DEFAULT '[]'
);

INSERT INTO user_levels (level_number, name, xp_required) VALUES
  (1,  'Beginner',         0),
  (2,  'Explorer',         500),
  (3,  'Learner',          1500),
  (4,  'Practitioner',     3500),
  (5,  'Advanced Learner', 7000),
  (6,  'Expert',           12000),
  (7,  'Master',           20000),
  (8,  'Champion',         30000),
  (9,  'Legend',           50000),
  (10, 'Grand Master',     100000);

-- =============================================================================
-- SECTION 4: USERS & AUTH
-- =============================================================================

CREATE TABLE users (
  id                  TEXT          PRIMARY KEY DEFAULT fn_generate_id('usr'),
  name                VARCHAR(255)  NOT NULL,
  email               VARCHAR(255)  UNIQUE NOT NULL,
  phone               VARCHAR(30),
  password_hash       VARCHAR(255),
  avatar_url          TEXT,
  bio                 TEXT,
  role                user_role_enum NOT NULL DEFAULT 'student',
  level               INT           NOT NULL DEFAULT 1 REFERENCES user_levels(level_number),
  xp                  BIGINT        NOT NULL DEFAULT 0,
  is_active           BOOLEAN       NOT NULL DEFAULT TRUE,
  is_banned           BOOLEAN       NOT NULL DEFAULT FALSE,
  ban_reason          TEXT,
  banned_until        TIMESTAMPTZ,
  email_verified      BOOLEAN       NOT NULL DEFAULT FALSE,
  email_verified_at   TIMESTAMPTZ,
  last_login_at       TIMESTAMPTZ,
  streak_days         INT           NOT NULL DEFAULT 0,
  longest_streak_days INT           NOT NULL DEFAULT 0,
  last_streak_date    DATE,
  oauth_provider      VARCHAR(30),
  oauth_provider_id   VARCHAR(255),
  referral_code       VARCHAR(20)   UNIQUE,
  referred_by_id      TEXT          REFERENCES users(id),
  preferences         JSONB         NOT NULL DEFAULT '{
    "language": "id",
    "notification_email": true,
    "notification_push": true,
    "playback_speed": 1.0,
    "video_quality": "auto"
  }',
  created_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
  deleted_at          TIMESTAMPTZ,

  CONSTRAINT chk_users_xp_positive     CHECK (xp >= 0),
  CONSTRAINT chk_users_streak_positive CHECK (streak_days >= 0),
  CONSTRAINT chk_users_email_format    CHECK (email ~* '^[A-Za-z0-9._%+-]+@[A-Za-z0-9.-]+\.[A-Za-z]{2,}$'),
  CONSTRAINT chk_users_oauth           CHECK (
    (oauth_provider IS NULL AND oauth_provider_id IS NULL) OR
    (oauth_provider IS NOT NULL AND oauth_provider_id IS NOT NULL)
  )
);

CREATE INDEX idx_users_email        ON users(email)          WHERE deleted_at IS NULL;
CREATE INDEX idx_users_role         ON users(role)           WHERE deleted_at IS NULL;
CREATE INDEX idx_users_is_active    ON users(is_active)      WHERE deleted_at IS NULL;
CREATE INDEX idx_users_created_at   ON users(created_at DESC);
CREATE INDEX idx_users_last_login   ON users(last_login_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX idx_users_referral_code ON users(referral_code) WHERE referral_code IS NOT NULL;
CREATE INDEX idx_users_name_trgm    ON users USING GIN (name gin_trgm_ops);

CREATE TRIGGER trg_users_updated_at
  BEFORE UPDATE ON users
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- Email Verification Tokens
CREATE TABLE email_verification_tokens (
  id         TEXT         PRIMARY KEY DEFAULT fn_generate_id('evt'),
  user_id    TEXT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash VARCHAR(255) NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ  NOT NULL,
  used_at    TIMESTAMPTZ,
  created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_evt_token_hash ON email_verification_tokens(token_hash);
CREATE INDEX idx_evt_user_id    ON email_verification_tokens(user_id);

-- Password Reset Tokens
CREATE TABLE password_reset_tokens (
  id         TEXT         PRIMARY KEY DEFAULT fn_generate_id('prt'),
  user_id    TEXT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash VARCHAR(255) NOT NULL UNIQUE,
  expires_at TIMESTAMPTZ  NOT NULL,
  used_at    TIMESTAMPTZ,
  ip         VARCHAR(45),
  created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_prt_token_hash ON password_reset_tokens(token_hash);
CREATE INDEX idx_prt_user_id    ON password_reset_tokens(user_id);

-- User Sessions (Refresh Tokens)
CREATE TABLE user_sessions (
  id                 TEXT          PRIMARY KEY DEFAULT fn_generate_id('sess'),
  user_id            TEXT          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  refresh_token_hash VARCHAR(255)  NOT NULL UNIQUE,
  device_id          VARCHAR(255),
  platform           platform_enum,
  user_agent         TEXT,
  ip                 VARCHAR(45),
  location_country   VARCHAR(2),
  location_city      VARCHAR(100),
  last_active_at     TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
  expires_at         TIMESTAMPTZ   NOT NULL,
  revoked_at         TIMESTAMPTZ,
  created_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_sessions_user_id    ON user_sessions(user_id);
CREATE INDEX idx_sessions_token_hash ON user_sessions(refresh_token_hash);
CREATE INDEX idx_sessions_expires_at ON user_sessions(expires_at);

-- Push Notification Tokens
CREATE TABLE push_tokens (
  id         TEXT          PRIMARY KEY DEFAULT fn_generate_id('pt'),
  user_id    TEXT          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token      TEXT          NOT NULL,
  platform   platform_enum NOT NULL,
  device_id  VARCHAR(255),
  is_active  BOOLEAN       NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, device_id)
);

CREATE INDEX idx_push_tokens_user_id  ON push_tokens(user_id)  WHERE is_active = TRUE;
CREATE INDEX idx_push_tokens_platform ON push_tokens(platform) WHERE is_active = TRUE;

CREATE TRIGGER trg_push_tokens_updated_at
  BEFORE UPDATE ON push_tokens
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- FIX BUG 1 + BUG 2: user_activity_log
--   BUG 2: BIGINT id needs a sequence for auto-increment
--   BUG 1: unique index must include partition key (created_at)
-- =============================================================================
CREATE SEQUENCE user_activity_log_id_seq;

CREATE TABLE user_activity_log (
  id         BIGINT       NOT NULL DEFAULT nextval('user_activity_log_id_seq'),
  user_id    TEXT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  action     VARCHAR(100) NOT NULL,
  metadata   JSONB        NOT NULL DEFAULT '{}',
  ip         VARCHAR(45),
  created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  PRIMARY KEY (id, created_at)
) PARTITION BY RANGE (created_at);

CREATE TABLE user_activity_log_2025_01 PARTITION OF user_activity_log FOR VALUES FROM ('2025-01-01') TO ('2025-02-01');
CREATE TABLE user_activity_log_2025_02 PARTITION OF user_activity_log FOR VALUES FROM ('2025-02-01') TO ('2025-03-01');
CREATE TABLE user_activity_log_2025_03 PARTITION OF user_activity_log FOR VALUES FROM ('2025-03-01') TO ('2025-04-01');
CREATE TABLE user_activity_log_2025_04 PARTITION OF user_activity_log FOR VALUES FROM ('2025-04-01') TO ('2025-05-01');
CREATE TABLE user_activity_log_2025_05 PARTITION OF user_activity_log FOR VALUES FROM ('2025-05-01') TO ('2025-06-01');
CREATE TABLE user_activity_log_2025_06 PARTITION OF user_activity_log FOR VALUES FROM ('2025-06-01') TO ('2025-07-01');
CREATE TABLE user_activity_log_2025_07 PARTITION OF user_activity_log FOR VALUES FROM ('2025-07-01') TO ('2025-08-01');
CREATE TABLE user_activity_log_2025_08 PARTITION OF user_activity_log FOR VALUES FROM ('2025-08-01') TO ('2025-09-01');
CREATE TABLE user_activity_log_2025_09 PARTITION OF user_activity_log FOR VALUES FROM ('2025-09-01') TO ('2025-10-01');
CREATE TABLE user_activity_log_2025_10 PARTITION OF user_activity_log FOR VALUES FROM ('2025-10-01') TO ('2025-11-01');
CREATE TABLE user_activity_log_2025_11 PARTITION OF user_activity_log FOR VALUES FROM ('2025-11-01') TO ('2025-12-01');
CREATE TABLE user_activity_log_2025_12 PARTITION OF user_activity_log FOR VALUES FROM ('2025-12-01') TO ('2026-01-01');
CREATE TABLE user_activity_log_2026_01 PARTITION OF user_activity_log FOR VALUES FROM ('2026-01-01') TO ('2026-02-01');
CREATE TABLE user_activity_log_2026_02 PARTITION OF user_activity_log FOR VALUES FROM ('2026-02-01') TO ('2026-03-01');
CREATE TABLE user_activity_log_2026_03 PARTITION OF user_activity_log FOR VALUES FROM ('2026-03-01') TO ('2026-04-01');
CREATE TABLE user_activity_log_2026_04 PARTITION OF user_activity_log FOR VALUES FROM ('2026-04-01') TO ('2026-05-01');
CREATE TABLE user_activity_log_2026_05 PARTITION OF user_activity_log FOR VALUES FROM ('2026-05-01') TO ('2026-06-01');
CREATE TABLE user_activity_log_2026_06 PARTITION OF user_activity_log FOR VALUES FROM ('2026-06-01') TO ('2026-07-01');
CREATE TABLE user_activity_log_2026_07 PARTITION OF user_activity_log FOR VALUES FROM ('2026-07-01') TO ('2026-08-01');
CREATE TABLE user_activity_log_2026_08 PARTITION OF user_activity_log FOR VALUES FROM ('2026-08-01') TO ('2026-09-01');
CREATE TABLE user_activity_log_2026_09 PARTITION OF user_activity_log FOR VALUES FROM ('2026-09-01') TO ('2026-10-01');
CREATE TABLE user_activity_log_2026_10 PARTITION OF user_activity_log FOR VALUES FROM ('2026-10-01') TO ('2026-11-01');
CREATE TABLE user_activity_log_2026_11 PARTITION OF user_activity_log FOR VALUES FROM ('2026-11-01') TO ('2026-12-01');
CREATE TABLE user_activity_log_2026_12 PARTITION OF user_activity_log FOR VALUES FROM ('2026-12-01') TO ('2027-01-01');
CREATE TABLE user_activity_log_default  PARTITION OF user_activity_log DEFAULT;

CREATE INDEX idx_ual_user_id ON user_activity_log(user_id, created_at DESC);
CREATE INDEX idx_ual_action  ON user_activity_log(action,  created_at DESC);

-- =============================================================================
-- SECTION 5: PACKAGES
-- (Subscriptions come later, after coupons are defined)
-- =============================================================================

CREATE TABLE packages (
  id            TEXT         PRIMARY KEY,
  name          VARCHAR(100) NOT NULL,
  description   TEXT,
  price_monthly BIGINT       NOT NULL DEFAULT 0,
  price_yearly  BIGINT       NOT NULL DEFAULT 0,
  currency      VARCHAR(10)  NOT NULL DEFAULT 'IDR',
  features      JSONB        NOT NULL DEFAULT '[]',
  limits        JSONB        NOT NULL DEFAULT '{
    "max_courses": 2,
    "max_quiz_attempts": 1,
    "video_quality": "480p",
    "storage_mb": 0,
    "download_materials": false,
    "certificate": false,
    "ai_recommendation": false,
    "offline_access": false,
    "api_access": false,
    "team_management": false,
    "custom_branding": false,
    "sso": false,
    "priority_support": false
  }',
  is_active   BOOLEAN     NOT NULL DEFAULT TRUE,
  is_popular  BOOLEAN     NOT NULL DEFAULT FALSE,
  is_free     BOOLEAN     NOT NULL DEFAULT FALSE,
  sort_order  INT         NOT NULL DEFAULT 0,
  trial_days  INT         NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT chk_packages_price_non_negative CHECK (price_monthly >= 0 AND price_yearly >= 0)
);

CREATE TRIGGER trg_packages_updated_at
  BEFORE UPDATE ON packages
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

INSERT INTO packages (id, name, description, price_monthly, price_yearly, currency, is_free, is_active, sort_order, limits, features) VALUES
(
  'free', 'Free', 'Mulai belajar tanpa biaya', 0, 0, 'IDR', TRUE, TRUE, 1,
  '{"max_courses": 2, "max_quiz_attempts": 1, "video_quality": "480p", "storage_mb": 0, "download_materials": false, "certificate": false, "ai_recommendation": false, "offline_access": false, "api_access": false}',
  '["basic_video", "basic_quiz", "basic_progress"]'
),
(
  'basic', 'Basic', 'Untuk pelajar yang serius', 99000, 999000, 'IDR', FALSE, TRUE, 2,
  '{"max_courses": 10, "max_quiz_attempts": 3, "video_quality": "720p", "storage_mb": 1024, "download_materials": true, "certificate": false, "ai_recommendation": false, "offline_access": false, "api_access": false}',
  '["hd_video", "quiz_3_attempts", "pdf_download", "progress_standard"]'
),
(
  'pro', 'Pro', 'Untuk profesional yang ingin berkembang', 299000, 2990000, 'IDR', FALSE, TRUE, 3,
  '{"max_courses": -1, "max_quiz_attempts": -1, "video_quality": "1080p", "storage_mb": 10240, "download_materials": true, "certificate": true, "ai_recommendation": true, "offline_access": false, "api_access": false}',
  '["fullhd_video", "unlimited_quiz", "all_download", "certificate", "ai_recommendation", "full_analytics"]'
),
(
  'enterprise', 'Enterprise', 'Solusi lengkap untuk organisasi', 0, 0, 'IDR', FALSE, TRUE, 4,
  '{"max_courses": -1, "max_quiz_attempts": -1, "video_quality": "4k", "storage_mb": -1, "download_materials": true, "certificate": true, "ai_recommendation": true, "offline_access": true, "api_access": true, "team_management": true, "custom_branding": true, "sso": true, "priority_support": true}',
  '["4k_video", "offline", "api_access", "team_management", "custom_branding", "sso", "dedicated_support"]'
);

-- =============================================================================
-- SECTION 6: CATEGORIES
-- =============================================================================

CREATE TABLE categories (
  id          TEXT         PRIMARY KEY DEFAULT fn_generate_id('cat'),
  name        VARCHAR(100) NOT NULL,
  slug        VARCHAR(120) UNIQUE NOT NULL,
  description TEXT,
  icon_url    TEXT,
  parent_id   TEXT         REFERENCES categories(id),
  sort_order  INT          NOT NULL DEFAULT 0,
  is_active   BOOLEAN      NOT NULL DEFAULT TRUE,
  created_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_categories_parent_id ON categories(parent_id);
CREATE INDEX idx_categories_slug      ON categories(slug);
CREATE INDEX idx_categories_is_active ON categories(is_active) WHERE is_active = TRUE;

CREATE TRIGGER trg_categories_updated_at
  BEFORE UPDATE ON categories
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 7: MEDIA / FILE STORAGE
-- =============================================================================

CREATE TABLE media (
  id               TEXT            PRIMARY KEY DEFAULT fn_generate_id('med'),
  uploader_id      TEXT            NOT NULL REFERENCES users(id),
  type             media_type_enum NOT NULL,
  original_name    VARCHAR(500)    NOT NULL,
  title            VARCHAR(500),
  mime_type        VARCHAR(100)    NOT NULL,
  size_bytes       BIGINT          NOT NULL DEFAULT 0,
  original_url     TEXT            NOT NULL,
  variants         JSONB           NOT NULL DEFAULT '{}',
  width            INT,
  height           INT,
  pages            INT,
  duration_seconds INT,
  is_downloadable  BOOLEAN         NOT NULL DEFAULT FALSE,
  context_type     VARCHAR(50),
  context_id       TEXT,
  storage_provider VARCHAR(50)     NOT NULL DEFAULT 's3',
  storage_key      TEXT,
  is_deleted       BOOLEAN         NOT NULL DEFAULT FALSE,
  created_at       TIMESTAMPTZ     NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ     NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_media_uploader_id ON media(uploader_id);
CREATE INDEX idx_media_type        ON media(type);
CREATE INDEX idx_media_context     ON media(context_type, context_id);
CREATE INDEX idx_media_is_deleted  ON media(is_deleted) WHERE is_deleted = FALSE;

CREATE TRIGGER trg_media_updated_at
  BEFORE UPDATE ON media
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 8: VIDEOS
-- =============================================================================

CREATE TABLE videos (
  id                          TEXT              PRIMARY KEY DEFAULT fn_generate_id('vid'),
  title                       VARCHAR(500)      NOT NULL,
  description                 TEXT,
  uploader_id                 TEXT              NOT NULL REFERENCES users(id),
  status                      video_status_enum NOT NULL DEFAULT 'uploading',
  duration_seconds            INT               NOT NULL DEFAULT 0,
  file_size_bytes             BIGINT            NOT NULL DEFAULT 0,
  original_url                TEXT,
  qualities                   JSONB             NOT NULL DEFAULT '{}',
  thumbnail_url               TEXT,
  chapters                    JSONB             NOT NULL DEFAULT '[]',
  subtitles                   JSONB             NOT NULL DEFAULT '[]',
  transcript_url              TEXT,
  has_transcript              BOOLEAN           NOT NULL DEFAULT FALSE,
  processing_job_id           TEXT,
  processing_progress_percent INT               NOT NULL DEFAULT 0,
  processing_error            TEXT,
  total_views                 BIGINT            NOT NULL DEFAULT 0,
  avg_watch_percent           NUMERIC(5,2)      NOT NULL DEFAULT 0,
  completion_rate             NUMERIC(5,2)      NOT NULL DEFAULT 0,
  storage_provider            VARCHAR(50)       NOT NULL DEFAULT 's3',
  cdn_url                     TEXT,
  created_at                  TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
  updated_at                  TIMESTAMPTZ       NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_videos_uploader_id ON videos(uploader_id);
CREATE INDEX idx_videos_status      ON videos(status);
CREATE INDEX idx_videos_created_at  ON videos(created_at DESC);

CREATE TRIGGER trg_videos_updated_at
  BEFORE UPDATE ON videos
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE video_subtitles (
  id         TEXT        PRIMARY KEY DEFAULT fn_generate_id('vsub'),
  video_id   TEXT        NOT NULL REFERENCES videos(id) ON DELETE CASCADE,
  language   VARCHAR(10) NOT NULL,
  label      VARCHAR(50) NOT NULL,
  url        TEXT        NOT NULL,
  format     VARCHAR(10) NOT NULL DEFAULT 'vtt',
  is_auto    BOOLEAN     NOT NULL DEFAULT FALSE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  UNIQUE(video_id, language)
);

CREATE INDEX idx_video_subtitles_video_id ON video_subtitles(video_id);

-- =============================================================================
-- SECTION 9: COUPONS
-- (Must come before subscriptions so coupon_id FK in subscriptions resolves)
-- =============================================================================

CREATE TABLE coupons (
  id                  TEXT             PRIMARY KEY DEFAULT fn_generate_id('cpn'),
  code                VARCHAR(50)      UNIQUE NOT NULL,
  type                coupon_type_enum NOT NULL,
  value               NUMERIC(10,2)    NOT NULL,
  max_uses            INT,
  uses_count          INT              NOT NULL DEFAULT 0,
  max_uses_per_user   INT              NOT NULL DEFAULT 1,
  valid_from          TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
  valid_until         TIMESTAMPTZ,
  applicable_packages TEXT[]           NOT NULL DEFAULT '{}',
  min_purchase_amount BIGINT           NOT NULL DEFAULT 0,
  is_active           BOOLEAN          NOT NULL DEFAULT TRUE,
  description         TEXT,
  created_by          TEXT             NOT NULL REFERENCES users(id),
  created_at          TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ      NOT NULL DEFAULT NOW(),

  CONSTRAINT chk_coupons_value_positive CHECK (value > 0),
  CONSTRAINT chk_coupons_percentage_max CHECK (type != 'percentage' OR value <= 100)
);

CREATE INDEX idx_coupons_code  ON coupons(code)                  WHERE is_active = TRUE;
CREATE INDEX idx_coupons_valid ON coupons(valid_from, valid_until) WHERE is_active = TRUE;

CREATE TRIGGER trg_coupons_updated_at
  BEFORE UPDATE ON coupons
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 10: COURSES
-- (Must come before subjects and topics — ORDER FIX)
-- =============================================================================

CREATE TABLE courses (
  id                       TEXT               PRIMARY KEY DEFAULT fn_generate_id('crs'),
  title                    VARCHAR(500)       NOT NULL,
  slug                     VARCHAR(550)       UNIQUE NOT NULL,
  description              TEXT,
  short_description        TEXT,
  thumbnail_url            TEXT,
  preview_video_id         TEXT               REFERENCES videos(id),
  category_id              TEXT               NOT NULL REFERENCES categories(id),
  subcategory_id           TEXT               REFERENCES categories(id),
  instructor_id            TEXT               NOT NULL REFERENCES users(id),
  level                    course_level_enum  NOT NULL DEFAULT 'all',
  language                 VARCHAR(10)        NOT NULL DEFAULT 'id',
  tags                     TEXT[]             NOT NULL DEFAULT '{}',
  what_you_will_learn      JSONB              NOT NULL DEFAULT '[]',
  requirements             JSONB              NOT NULL DEFAULT '[]',
  target_audience          JSONB              NOT NULL DEFAULT '[]',
  required_packages        TEXT[]             NOT NULL DEFAULT '{}',
  is_free                  BOOLEAN            NOT NULL DEFAULT FALSE,
  status                   course_status_enum NOT NULL DEFAULT 'draft',
  is_published             BOOLEAN            NOT NULL DEFAULT FALSE,
  is_featured              BOOLEAN            NOT NULL DEFAULT FALSE,
  is_bestseller            BOOLEAN            NOT NULL DEFAULT FALSE,
  certificate_available    BOOLEAN            NOT NULL DEFAULT FALSE,
  total_subjects           INT                NOT NULL DEFAULT 0,
  total_topics             INT                NOT NULL DEFAULT 0,
  total_duration_minutes   INT                NOT NULL DEFAULT 0,
  total_students           INT                NOT NULL DEFAULT 0,
  total_quizzes            INT                NOT NULL DEFAULT 0,
  total_assignments        INT                NOT NULL DEFAULT 0,
  rating_avg               NUMERIC(3,2)       NOT NULL DEFAULT 0,
  rating_count             INT                NOT NULL DEFAULT 0,
  completion_rate          NUMERIC(5,2)       NOT NULL DEFAULT 0,
  review_note              TEXT,
  reviewed_by              TEXT               REFERENCES users(id),
  reviewed_at              TIMESTAMPTZ,
  published_at             TIMESTAMPTZ,
  archived_at              TIMESTAMPTZ,
  created_at               TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  deleted_at               TIMESTAMPTZ,

  CONSTRAINT chk_courses_rating CHECK (rating_avg >= 0 AND rating_avg <= 5)
);

CREATE INDEX idx_courses_instructor_id     ON courses(instructor_id);
CREATE INDEX idx_courses_category_id       ON courses(category_id);
CREATE INDEX idx_courses_status            ON courses(status);
CREATE INDEX idx_courses_is_published      ON courses(is_published)      WHERE is_published = TRUE;
CREATE INDEX idx_courses_is_featured       ON courses(is_featured)       WHERE is_featured = TRUE;
CREATE INDEX idx_courses_level             ON courses(level);
CREATE INDEX idx_courses_language          ON courses(language);
CREATE INDEX idx_courses_rating_avg        ON courses(rating_avg DESC);
CREATE INDEX idx_courses_total_students    ON courses(total_students DESC);
CREATE INDEX idx_courses_published_at      ON courses(published_at DESC);
CREATE INDEX idx_courses_tags              ON courses USING GIN (tags);
CREATE INDEX idx_courses_required_packages ON courses USING GIN (required_packages);
CREATE INDEX idx_courses_title_trgm        ON courses USING GIN (title gin_trgm_ops);
CREATE INDEX idx_courses_deleted_at        ON courses(deleted_at)        WHERE deleted_at IS NULL;

CREATE TRIGGER trg_courses_updated_at
  BEFORE UPDATE ON courses
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 11: SUBJECTS
-- (Depends on courses — ORDER FIX: moved after courses)
-- =============================================================================

CREATE TABLE subjects (
  id                     TEXT         PRIMARY KEY DEFAULT fn_generate_id('subj'),
  course_id              TEXT         NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  title                  VARCHAR(500) NOT NULL,
  description            TEXT,
  sort_order             INT          NOT NULL DEFAULT 0,
  is_free_preview        BOOLEAN      NOT NULL DEFAULT FALSE,
  total_topics           INT          NOT NULL DEFAULT 0,
  total_duration_minutes INT          NOT NULL DEFAULT 0,
  created_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at             TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_subjects_course_id  ON subjects(course_id);
CREATE INDEX idx_subjects_sort_order ON subjects(course_id, sort_order);

CREATE TRIGGER trg_subjects_updated_at
  BEFORE UPDATE ON subjects
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 12: TOPICS
-- (Depends on subjects — ORDER FIX: moved after subjects)
-- =============================================================================

CREATE TABLE topics (
  id                         TEXT               PRIMARY KEY DEFAULT fn_generate_id('top'),
  subject_id                 TEXT               NOT NULL REFERENCES subjects(id) ON DELETE CASCADE,
  title                      VARCHAR(500)       NOT NULL,
  description                TEXT,
  sort_order                 INT                NOT NULL DEFAULT 0,
  material_type              material_type_enum NOT NULL DEFAULT 'mixed',
  is_free_preview            BOOLEAN            NOT NULL DEFAULT FALSE,
  is_mandatory               BOOLEAN            NOT NULL DEFAULT TRUE,
  estimated_duration_minutes INT                NOT NULL DEFAULT 0,
  quiz_count                 INT                NOT NULL DEFAULT 0,
  assignment_count           INT                NOT NULL DEFAULT 0,
  created_at                 TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  updated_at                 TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_topics_subject_id  ON topics(subject_id);
CREATE INDEX idx_topics_sort_order  ON topics(subject_id, sort_order);

CREATE TRIGGER trg_topics_updated_at
  BEFORE UPDATE ON topics
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 13: VIDEO UPLOAD PARTS
-- (Depends on topics — ORDER FIX: moved after topics)
-- FIX BUG 10: topic_id has FK to topics
-- =============================================================================

CREATE TABLE video_upload_parts (
  id           TEXT        PRIMARY KEY DEFAULT fn_generate_id('vup'),
  upload_id    TEXT        NOT NULL,
  video_id     TEXT        REFERENCES videos(id),
  user_id      TEXT        NOT NULL REFERENCES users(id),
  topic_id     TEXT        REFERENCES topics(id),   -- FIX BUG 10
  file_name    VARCHAR(500),
  file_size    BIGINT,
  mime_type    VARCHAR(100),
  total_chunks INT,
  parts        JSONB       NOT NULL DEFAULT '[]',
  status       VARCHAR(30) NOT NULL DEFAULT 'in_progress',
  expires_at   TIMESTAMPTZ NOT NULL,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_vup_upload_id ON video_upload_parts(upload_id);
CREATE INDEX idx_vup_user_id   ON video_upload_parts(user_id);

-- =============================================================================
-- SECTION 14: MATERIALS
-- (Depends on topics, videos, media)
-- =============================================================================

CREATE TABLE materials (
  id                           TEXT               PRIMARY KEY DEFAULT fn_generate_id('mat'),
  topic_id                     TEXT               NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  type                         material_type_enum NOT NULL,
  sort_order                   INT                NOT NULL DEFAULT 0,
  video_id                     TEXT               REFERENCES videos(id),
  article_content              TEXT,
  article_reading_time_minutes INT,
  media_id                     TEXT               REFERENCES media(id),
  external_url                 TEXT,
  external_label               VARCHAR(255),
  title                        VARCHAR(500),
  description                  TEXT,
  is_downloadable              BOOLEAN            NOT NULL DEFAULT FALSE,
  created_at                   TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  updated_at                   TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_materials_topic_id ON materials(topic_id);
CREATE INDEX idx_materials_video_id ON materials(video_id) WHERE video_id IS NOT NULL;
CREATE INDEX idx_materials_media_id ON materials(media_id) WHERE media_id IS NOT NULL;

CREATE TRIGGER trg_materials_updated_at
  BEFORE UPDATE ON materials
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 15: SUBSCRIPTIONS, COUPON USAGES, INVOICES
-- (subscriptions depends on packages + coupons; coupon_usages depends on subscriptions)
-- =============================================================================

CREATE TABLE subscriptions (
  id                   TEXT                     PRIMARY KEY DEFAULT fn_generate_id('sub'),
  user_id              TEXT                     NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  package_id           TEXT                     NOT NULL REFERENCES packages(id),
  status               subscription_status_enum NOT NULL DEFAULT 'pending_payment',
  billing_cycle        billing_cycle_enum       NOT NULL,
  amount               BIGINT                   NOT NULL,
  currency             VARCHAR(10)              NOT NULL DEFAULT 'IDR',
  discount_amount      BIGINT                   NOT NULL DEFAULT 0,
  final_amount         BIGINT                   NOT NULL,
  auto_renew           BOOLEAN                  NOT NULL DEFAULT TRUE,
  trial_ends_at        TIMESTAMPTZ,
  started_at           TIMESTAMPTZ,
  expires_at           TIMESTAMPTZ,
  next_billing_date    TIMESTAMPTZ,
  cancelled_at         TIMESTAMPTZ,
  cancel_reason        TEXT,
  cancel_reason_detail TEXT,
  payment_provider     VARCHAR(50),
  external_ref         VARCHAR(255),
  coupon_id            TEXT                     REFERENCES coupons(id),
  metadata             JSONB                    NOT NULL DEFAULT '{}',
  created_at           TIMESTAMPTZ              NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ              NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_subscriptions_user_id    ON subscriptions(user_id);
CREATE INDEX idx_subscriptions_status     ON subscriptions(status);
CREATE INDEX idx_subscriptions_package_id ON subscriptions(package_id);
CREATE INDEX idx_subscriptions_expires_at ON subscriptions(expires_at) WHERE status = 'active';

CREATE TRIGGER trg_subscriptions_updated_at
  BEFORE UPDATE ON subscriptions
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- FIX BUG 9: subscription_id has FK to subscriptions (now possible since subscriptions exists)
CREATE TABLE coupon_usages (
  id              TEXT        PRIMARY KEY DEFAULT fn_generate_id('cpu'),
  coupon_id       TEXT        NOT NULL REFERENCES coupons(id),
  user_id         TEXT        NOT NULL REFERENCES users(id),
  subscription_id TEXT        REFERENCES subscriptions(id),  -- FIX BUG 9
  discount_amount BIGINT      NOT NULL DEFAULT 0,
  used_at         TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  UNIQUE(coupon_id, user_id)
);

CREATE INDEX idx_coupon_usages_coupon_id ON coupon_usages(coupon_id);
CREATE INDEX idx_coupon_usages_user_id   ON coupon_usages(user_id);

-- Payment Invoices
CREATE TABLE invoices (
  id                  TEXT                PRIMARY KEY DEFAULT fn_generate_id('inv'),
  subscription_id     TEXT                NOT NULL REFERENCES subscriptions(id),
  user_id             TEXT                NOT NULL REFERENCES users(id),
  invoice_number      VARCHAR(50)         UNIQUE NOT NULL,
  amount              BIGINT              NOT NULL,
  discount_amount     BIGINT              NOT NULL DEFAULT 0,
  tax_amount          BIGINT              NOT NULL DEFAULT 0,
  final_amount        BIGINT              NOT NULL,
  currency            VARCHAR(10)         NOT NULL DEFAULT 'IDR',
  status              payment_status_enum NOT NULL DEFAULT 'pending',
  payment_provider    VARCHAR(50),
  payment_method      VARCHAR(50),
  external_invoice_id VARCHAR(255),
  external_payment_id VARCHAR(255),
  payment_url         TEXT,
  pdf_url             TEXT,
  paid_at             TIMESTAMPTZ,
  refunded_at         TIMESTAMPTZ,
  refund_amount       BIGINT              NOT NULL DEFAULT 0,
  refund_reason       TEXT,
  metadata            JSONB               NOT NULL DEFAULT '{}',
  due_date            TIMESTAMPTZ,
  created_at          TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_invoices_subscription_id ON invoices(subscription_id);
CREATE INDEX idx_invoices_user_id         ON invoices(user_id);
CREATE INDEX idx_invoices_status          ON invoices(status);
CREATE INDEX idx_invoices_invoice_number  ON invoices(invoice_number);
CREATE INDEX idx_invoices_paid_at         ON invoices(paid_at DESC) WHERE status = 'paid';

CREATE TRIGGER trg_invoices_updated_at
  BEFORE UPDATE ON invoices
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 16: ENROLLMENTS & PROGRESS
-- =============================================================================

CREATE TABLE enrollments (
  id               TEXT         PRIMARY KEY DEFAULT fn_generate_id('enr'),
  user_id          TEXT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id        TEXT         NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  progress_percent NUMERIC(5,2) NOT NULL DEFAULT 0,
  enrolled_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  last_accessed_at TIMESTAMPTZ,
  completed_at     TIMESTAMPTZ,
  last_topic_id    TEXT         REFERENCES topics(id),
  access_until     TIMESTAMPTZ,
  is_active        BOOLEAN      NOT NULL DEFAULT TRUE,
  enrolled_via     VARCHAR(50)  NOT NULL DEFAULT 'self',
  created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, course_id),
  CONSTRAINT chk_enrollments_progress CHECK (progress_percent >= 0 AND progress_percent <= 100)
);

CREATE INDEX idx_enrollments_user_id       ON enrollments(user_id)                       WHERE is_active = TRUE;
CREATE INDEX idx_enrollments_course_id     ON enrollments(course_id);
CREATE INDEX idx_enrollments_completed_at  ON enrollments(completed_at)                  WHERE completed_at IS NOT NULL;
CREATE INDEX idx_enrollments_progress      ON enrollments(course_id, progress_percent);
CREATE INDEX idx_enrollments_last_accessed ON enrollments(user_id, last_accessed_at DESC);

CREATE TRIGGER trg_enrollments_updated_at
  BEFORE UPDATE ON enrollments
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE OR REPLACE FUNCTION fn_enrollment_count_sync()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    UPDATE courses SET total_students = total_students + 1 WHERE id = NEW.course_id;
  ELSIF TG_OP = 'DELETE' THEN
    UPDATE courses SET total_students = GREATEST(total_students - 1, 0) WHERE id = OLD.course_id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_enrollments_count_sync
  AFTER INSERT OR DELETE ON enrollments
  FOR EACH ROW EXECUTE FUNCTION fn_enrollment_count_sync();

-- Topic Progress
CREATE TABLE topic_progress (
  id                      TEXT         PRIMARY KEY DEFAULT fn_generate_id('tp'),
  user_id                 TEXT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  topic_id                TEXT         NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  enrollment_id           TEXT         NOT NULL REFERENCES enrollments(id) ON DELETE CASCADE,
  is_completed            BOOLEAN      NOT NULL DEFAULT FALSE,
  completed_at            TIMESTAMPTZ,
  video_watch_percent     NUMERIC(5,2) NOT NULL DEFAULT 0,
  video_last_position_sec INT          NOT NULL DEFAULT 0,
  video_total_watched_sec INT          NOT NULL DEFAULT 0,
  article_read            BOOLEAN      NOT NULL DEFAULT FALSE,
  article_read_at         TIMESTAMPTZ,
  article_read_percent    NUMERIC(5,2) NOT NULL DEFAULT 0,
  quiz_passed             BOOLEAN      NOT NULL DEFAULT FALSE,
  quiz_best_score         NUMERIC(5,2),
  assignment_submitted    BOOLEAN      NOT NULL DEFAULT FALSE,
  assignment_passed       BOOLEAN      NOT NULL DEFAULT FALSE,
  first_accessed_at       TIMESTAMPTZ,
  last_accessed_at        TIMESTAMPTZ,
  total_time_spent_sec    INT          NOT NULL DEFAULT 0,
  updated_at              TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, topic_id),
  CONSTRAINT chk_tp_video_percent CHECK (video_watch_percent >= 0 AND video_watch_percent <= 100)
);

CREATE INDEX idx_topic_progress_user_id       ON topic_progress(user_id);
CREATE INDEX idx_topic_progress_topic_id      ON topic_progress(topic_id);
CREATE INDEX idx_topic_progress_enrollment_id ON topic_progress(enrollment_id);
CREATE INDEX idx_topic_progress_is_completed  ON topic_progress(is_completed);

CREATE OR REPLACE FUNCTION fn_topic_completed_sync()
RETURNS TRIGGER AS $$
DECLARE
  v_course_id TEXT;
BEGIN
  IF NEW.is_completed = TRUE AND (OLD.is_completed IS DISTINCT FROM TRUE) THEN
    SELECT s.course_id INTO v_course_id
    FROM topics t
    JOIN subjects s ON s.id = t.subject_id
    WHERE t.id = NEW.topic_id;

    PERFORM fn_recalculate_enrollment_progress(NEW.user_id, v_course_id);
    PERFORM fn_award_xp(NEW.user_id, 50, 'topic_completed', 'Completed topic: ' || NEW.topic_id, NEW.topic_id);
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_topic_progress_completed
  AFTER UPDATE ON topic_progress
  FOR EACH ROW EXECUTE FUNCTION fn_topic_completed_sync();

-- =============================================================================
-- SECTION 17: WATCH SESSIONS
-- FIX BUG 3: PRIMARY KEY includes partition key (id, started_at)
-- =============================================================================

CREATE TABLE watch_sessions (
  id               TEXT          NOT NULL DEFAULT fn_generate_id('ws'),
  user_id          TEXT          NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  video_id         TEXT          NOT NULL REFERENCES videos(id),
  topic_id         TEXT          REFERENCES topics(id),
  enrollment_id    TEXT          REFERENCES enrollments(id),
  quality          VARCHAR(10)   NOT NULL DEFAULT '720p',
  device           platform_enum,
  playback_speed   NUMERIC(3,1)  NOT NULL DEFAULT 1.0,
  position_seconds INT           NOT NULL DEFAULT 0,
  watched_seconds  INT           NOT NULL DEFAULT 0,
  total_seconds    INT           NOT NULL DEFAULT 0,
  watch_percent    NUMERIC(5,2)  NOT NULL DEFAULT 0,
  is_completed     BOOLEAN       NOT NULL DEFAULT FALSE,
  watched_segments JSONB         NOT NULL DEFAULT '[]',
  started_at       TIMESTAMPTZ   NOT NULL DEFAULT NOW(),
  last_updated_at  TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

  PRIMARY KEY (id, started_at)   -- FIX BUG 3
) PARTITION BY RANGE (started_at);

CREATE TABLE watch_sessions_2025_q1 PARTITION OF watch_sessions FOR VALUES FROM ('2025-01-01') TO ('2025-04-01');
CREATE TABLE watch_sessions_2025_q2 PARTITION OF watch_sessions FOR VALUES FROM ('2025-04-01') TO ('2025-07-01');
CREATE TABLE watch_sessions_2025_q3 PARTITION OF watch_sessions FOR VALUES FROM ('2025-07-01') TO ('2025-10-01');
CREATE TABLE watch_sessions_2025_q4 PARTITION OF watch_sessions FOR VALUES FROM ('2025-10-01') TO ('2026-01-01');
CREATE TABLE watch_sessions_2026_q1 PARTITION OF watch_sessions FOR VALUES FROM ('2026-01-01') TO ('2026-04-01');
CREATE TABLE watch_sessions_2026_q2 PARTITION OF watch_sessions FOR VALUES FROM ('2026-04-01') TO ('2026-07-01');
CREATE TABLE watch_sessions_2026_q3 PARTITION OF watch_sessions FOR VALUES FROM ('2026-07-01') TO ('2026-10-01');
CREATE TABLE watch_sessions_2026_q4 PARTITION OF watch_sessions FOR VALUES FROM ('2026-10-01') TO ('2027-01-01');
CREATE TABLE watch_sessions_default PARTITION OF watch_sessions DEFAULT;

CREATE INDEX idx_ws_user_video ON watch_sessions(user_id, video_id);
CREATE INDEX idx_ws_topic_id   ON watch_sessions(topic_id);
CREATE INDEX idx_ws_started_at ON watch_sessions(started_at DESC);

-- =============================================================================
-- SECTION 18: QUIZ ENGINE
-- =============================================================================

CREATE TABLE quizzes (
  id                   TEXT             PRIMARY KEY DEFAULT fn_generate_id('quiz'),
  topic_id             TEXT             NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  title                VARCHAR(500)     NOT NULL,
  description          TEXT,
  instructions         TEXT,
  time_limit_minutes   INT              NOT NULL DEFAULT 0,
  passing_score        INT              NOT NULL DEFAULT 70,
  max_attempts         INT              NOT NULL DEFAULT -1,
  shuffle_questions    BOOLEAN          NOT NULL DEFAULT FALSE,
  shuffle_options      BOOLEAN          NOT NULL DEFAULT FALSE,
  show_correct_answers show_answer_enum NOT NULL DEFAULT 'after_submission',
  show_explanations    BOOLEAN          NOT NULL DEFAULT TRUE,
  allow_review         BOOLEAN          NOT NULL DEFAULT TRUE,
  required_to_advance  BOOLEAN          NOT NULL DEFAULT FALSE,
  is_proctored         BOOLEAN          NOT NULL DEFAULT FALSE,
  total_points         INT              NOT NULL DEFAULT 0,
  question_count       INT              NOT NULL DEFAULT 0,
  total_attempts       INT              NOT NULL DEFAULT 0,
  avg_score            NUMERIC(5,2)     NOT NULL DEFAULT 0,
  pass_rate            NUMERIC(5,2)     NOT NULL DEFAULT 0,
  is_active            BOOLEAN          NOT NULL DEFAULT TRUE,
  created_at           TIMESTAMPTZ      NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ      NOT NULL DEFAULT NOW(),

  CONSTRAINT chk_quiz_passing_score CHECK (passing_score >= 0 AND passing_score <= 100),
  CONSTRAINT chk_quiz_time_limit    CHECK (time_limit_minutes >= 0)
);

CREATE INDEX idx_quizzes_topic_id  ON quizzes(topic_id);
CREATE INDEX idx_quizzes_is_active ON quizzes(is_active) WHERE is_active = TRUE;

CREATE TRIGGER trg_quizzes_updated_at
  BEFORE UPDATE ON quizzes
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE questions (
  id                      TEXT               PRIMARY KEY DEFAULT fn_generate_id('q'),
  quiz_id                 TEXT               NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
  type                    question_type_enum NOT NULL,
  content                 JSONB              NOT NULL,
  options                 JSONB,
  correct_answer          JSONB,
  explanation             TEXT,
  points                  INT                NOT NULL DEFAULT 10,
  difficulty              difficulty_enum    NOT NULL DEFAULT 'medium',
  sort_order              INT                NOT NULL DEFAULT 0,
  tags                    TEXT[]             NOT NULL DEFAULT '{}',
  time_limit_seconds      INT,
  min_words               INT,
  max_words               INT,
  grading_rubric          TEXT,
  requires_manual_grading BOOLEAN            NOT NULL DEFAULT FALSE,
  pairs                   JSONB,
  created_at              TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  updated_at              TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_questions_quiz_id    ON questions(quiz_id);
CREATE INDEX idx_questions_sort_order ON questions(quiz_id, sort_order);
CREATE INDEX idx_questions_difficulty ON questions(difficulty);
CREATE INDEX idx_questions_tags       ON questions USING GIN (tags);

CREATE TRIGGER trg_questions_updated_at
  BEFORE UPDATE ON questions
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE OR REPLACE FUNCTION fn_quiz_stats_sync()
RETURNS TRIGGER AS $$
BEGIN
  IF TG_OP = 'INSERT' THEN
    UPDATE quizzes SET question_count = question_count + 1, total_points = total_points + NEW.points WHERE id = NEW.quiz_id;
  ELSIF TG_OP = 'DELETE' THEN
    UPDATE quizzes SET question_count = GREATEST(question_count - 1, 0), total_points = GREATEST(total_points - OLD.points, 0) WHERE id = OLD.quiz_id;
  ELSIF TG_OP = 'UPDATE' THEN
    UPDATE quizzes SET total_points = total_points - OLD.points + NEW.points WHERE id = NEW.quiz_id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_questions_quiz_stats
  AFTER INSERT OR DELETE OR UPDATE OF points ON questions
  FOR EACH ROW EXECUTE FUNCTION fn_quiz_stats_sync();

-- Quiz Attempts
CREATE TABLE quiz_attempts (
  id                 TEXT                PRIMARY KEY DEFAULT fn_generate_id('att'),
  quiz_id            TEXT                NOT NULL REFERENCES quizzes(id),
  user_id            TEXT                NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  enrollment_id      TEXT                REFERENCES enrollments(id),
  attempt_number     INT                 NOT NULL DEFAULT 1,
  status             attempt_status_enum NOT NULL DEFAULT 'in_progress',
  score              NUMERIC(8,2),
  max_score          NUMERIC(8,2),
  percentage         NUMERIC(5,2),
  passed             BOOLEAN,
  time_spent_seconds INT,
  grading_status     grading_status_enum NOT NULL DEFAULT 'auto_graded',
  question_order     JSONB               NOT NULL DEFAULT '[]',
  submitted_at       TIMESTAMPTZ,
  started_at         TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
  expires_at         TIMESTAMPTZ,
  ip                 VARCHAR(45),
  device             platform_enum,
  created_at         TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
  updated_at         TIMESTAMPTZ         NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_quiz_attempts_quiz_id    ON quiz_attempts(quiz_id);
CREATE INDEX idx_quiz_attempts_user_id    ON quiz_attempts(user_id);
CREATE INDEX idx_quiz_attempts_user_quiz  ON quiz_attempts(user_id, quiz_id);
CREATE INDEX idx_quiz_attempts_status     ON quiz_attempts(status);
CREATE INDEX idx_quiz_attempts_started_at ON quiz_attempts(started_at DESC);

CREATE TRIGGER trg_quiz_attempts_updated_at
  BEFORE UPDATE ON quiz_attempts
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- Answers
CREATE TABLE answers (
  id                   TEXT         PRIMARY KEY DEFAULT fn_generate_id('ans'),
  attempt_id           TEXT         NOT NULL REFERENCES quiz_attempts(id) ON DELETE CASCADE,
  question_id          TEXT         NOT NULL REFERENCES questions(id),
  answer               JSONB        NOT NULL DEFAULT '{}',
  is_correct           BOOLEAN,
  is_partially_correct BOOLEAN      NOT NULL DEFAULT FALSE,
  points_earned        NUMERIC(8,2) NOT NULL DEFAULT 0,
  points_max           NUMERIC(8,2) NOT NULL DEFAULT 0,
  feedback             TEXT,
  time_spent_sec       INT,
  graded_by            TEXT         REFERENCES users(id),
  graded_at            TIMESTAMPTZ,
  created_at           TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  UNIQUE(attempt_id, question_id)
);

CREATE INDEX idx_answers_attempt_id  ON answers(attempt_id);
CREATE INDEX idx_answers_question_id ON answers(question_id);
CREATE INDEX idx_answers_graded_by   ON answers(graded_by) WHERE graded_by IS NOT NULL;

CREATE OR REPLACE FUNCTION fn_quiz_passed_sync()
RETURNS TRIGGER AS $$
DECLARE
  v_topic_id TEXT;
  v_xp       INT;
BEGIN
  IF NEW.status = 'graded' AND NEW.passed = TRUE AND
     (OLD.status IS DISTINCT FROM 'graded' OR OLD.passed IS DISTINCT FROM TRUE) THEN

    SELECT t.id INTO v_topic_id
    FROM quizzes qz
    JOIN topics t ON t.id = qz.topic_id
    WHERE qz.id = NEW.quiz_id;

    v_xp := CASE WHEN NEW.attempt_number = 1 THEN 100 ELSE 50 END;
    PERFORM fn_award_xp(NEW.user_id, v_xp, 'quiz_passed', 'Passed quiz: ' || NEW.quiz_id, NEW.quiz_id);

    UPDATE topic_progress
    SET quiz_passed     = TRUE,
        quiz_best_score = GREATEST(COALESCE(quiz_best_score, 0), NEW.percentage),
        updated_at      = NOW()
    WHERE user_id = NEW.user_id AND topic_id = v_topic_id;

    UPDATE quizzes
    SET total_attempts = total_attempts + 1,
        pass_rate = (
          SELECT ROUND(COUNT(*) FILTER (WHERE passed = TRUE)::NUMERIC / NULLIF(COUNT(*), 0) * 100, 2)
          FROM quiz_attempts WHERE quiz_id = NEW.quiz_id AND status = 'graded'
        ),
        avg_score = (
          SELECT ROUND(AVG(percentage), 2)
          FROM quiz_attempts WHERE quiz_id = NEW.quiz_id AND status = 'graded'
        )
    WHERE id = NEW.quiz_id;
  END IF;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_quiz_passed_sync
  AFTER UPDATE ON quiz_attempts
  FOR EACH ROW EXECUTE FUNCTION fn_quiz_passed_sync();

-- =============================================================================
-- SECTION 19: ASSIGNMENTS
-- =============================================================================

CREATE TABLE assignments (
  id                       TEXT         PRIMARY KEY DEFAULT fn_generate_id('asn'),
  topic_id                 TEXT         NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  title                    VARCHAR(500) NOT NULL,
  description              TEXT,
  instructions             TEXT,
  due_date                 TIMESTAMPTZ,
  max_score                INT          NOT NULL DEFAULT 100,
  passing_score            INT          NOT NULL DEFAULT 70,
  submission_types         JSONB        NOT NULL DEFAULT '["file_upload"]',
  allowed_file_types       TEXT[]       NOT NULL DEFAULT '{}',
  max_file_size_mb         INT          NOT NULL DEFAULT 50,
  max_files                INT          NOT NULL DEFAULT 3,
  allow_late_submission    BOOLEAN      NOT NULL DEFAULT FALSE,
  late_penalty_pct_per_day NUMERIC(5,2) NOT NULL DEFAULT 0,
  rubric                   JSONB        NOT NULL DEFAULT '[]',
  peer_review_enabled      BOOLEAN      NOT NULL DEFAULT FALSE,
  required_to_advance      BOOLEAN      NOT NULL DEFAULT FALSE,
  is_active                BOOLEAN      NOT NULL DEFAULT TRUE,
  total_submissions        INT          NOT NULL DEFAULT 0,
  total_graded             INT          NOT NULL DEFAULT 0,
  avg_score                NUMERIC(5,2),
  created_at               TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at               TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_assignments_topic_id  ON assignments(topic_id);
CREATE INDEX idx_assignments_due_date  ON assignments(due_date) WHERE due_date IS NOT NULL;
CREATE INDEX idx_assignments_is_active ON assignments(is_active) WHERE is_active = TRUE;

CREATE TRIGGER trg_assignments_updated_at
  BEFORE UPDATE ON assignments
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- FIX BUG 8: prefix changed from 'sub' to 'asub' to avoid collision with subscriptions
CREATE TABLE assignment_submissions (
  id              TEXT                   PRIMARY KEY DEFAULT fn_generate_id('asub'),  -- FIX BUG 8
  assignment_id   TEXT                   NOT NULL REFERENCES assignments(id) ON DELETE CASCADE,
  user_id         TEXT                   NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  enrollment_id   TEXT                   REFERENCES enrollments(id),
  text_response   TEXT,
  url             TEXT,
  status          submission_status_enum NOT NULL DEFAULT 'submitted',
  is_late         BOOLEAN                NOT NULL DEFAULT FALSE,
  late_hours      INT                    NOT NULL DEFAULT 0,
  penalty_percent NUMERIC(5,2)           NOT NULL DEFAULT 0,
  score           NUMERIC(8,2),
  max_score       INT,
  final_score     NUMERIC(8,2),
  rubric_scores   JSONB,
  feedback        TEXT,
  graded_by       TEXT                   REFERENCES users(id),
  graded_at       TIMESTAMPTZ,
  returned_at     TIMESTAMPTZ,
  submitted_at    TIMESTAMPTZ            NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ            NOT NULL DEFAULT NOW(),

  UNIQUE(assignment_id, user_id)
);

CREATE INDEX idx_assignment_subs_assignment_id ON assignment_submissions(assignment_id);
CREATE INDEX idx_assignment_subs_user_id       ON assignment_submissions(user_id);
CREATE INDEX idx_assignment_subs_status        ON assignment_submissions(status);
CREATE INDEX idx_assignment_subs_graded_by     ON assignment_submissions(graded_by) WHERE graded_by IS NOT NULL;

CREATE TRIGGER trg_assignment_subs_updated_at
  BEFORE UPDATE ON assignment_submissions
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE assignment_submission_files (
  id              TEXT         PRIMARY KEY DEFAULT fn_generate_id('asf'),
  submission_id   TEXT         NOT NULL REFERENCES assignment_submissions(id) ON DELETE CASCADE,
  media_id        TEXT         REFERENCES media(id),
  file_name       VARCHAR(500) NOT NULL,
  file_size_bytes BIGINT       NOT NULL DEFAULT 0,
  mime_type       VARCHAR(100),
  url             TEXT         NOT NULL,
  created_at      TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_asf_submission_id ON assignment_submission_files(submission_id);

CREATE OR REPLACE FUNCTION fn_assignment_stats_sync()
RETURNS TRIGGER AS $$
BEGIN
  UPDATE assignments
  SET
    total_submissions = (SELECT COUNT(*)        FROM assignment_submissions WHERE assignment_id = NEW.assignment_id),
    total_graded      = (SELECT COUNT(*)        FROM assignment_submissions WHERE assignment_id = NEW.assignment_id AND status = 'graded'),
    avg_score         = (SELECT ROUND(AVG(final_score), 2) FROM assignment_submissions WHERE assignment_id = NEW.assignment_id AND final_score IS NOT NULL)
  WHERE id = NEW.assignment_id;
  RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_assignment_stats
  AFTER INSERT OR UPDATE ON assignment_submissions
  FOR EACH ROW EXECUTE FUNCTION fn_assignment_stats_sync();

-- =============================================================================
-- SECTION 20: GRADING CONFIGURATION
-- =============================================================================

CREATE TABLE course_grading_configs (
  id             TEXT                PRIMARY KEY DEFAULT fn_generate_id('cgc'),
  course_id      TEXT                UNIQUE NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  grading_scheme grading_scheme_enum NOT NULL DEFAULT 'percentage',
  grade_weights  JSONB               NOT NULL DEFAULT '{
    "quizzes": 40,
    "assignments": 40,
    "participation": 10,
    "final_exam": 10
  }',
  letter_grades  JSONB               NOT NULL DEFAULT '[
    {"grade": "A", "min_percent": 90,  "max_percent": 100,   "gpa": 4.0},
    {"grade": "B", "min_percent": 80,  "max_percent": 89.99, "gpa": 3.0},
    {"grade": "C", "min_percent": 70,  "max_percent": 79.99, "gpa": 2.0},
    {"grade": "D", "min_percent": 60,  "max_percent": 69.99, "gpa": 1.0},
    {"grade": "F", "min_percent": 0,   "max_percent": 59.99, "gpa": 0.0}
  ]',
  passing_grade          VARCHAR(5)  NOT NULL DEFAULT 'C',
  drop_lowest_quiz_count INT         NOT NULL DEFAULT 0,
  created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_cgc_updated_at
  BEFORE UPDATE ON course_grading_configs
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE student_course_grades (
  id                  TEXT         PRIMARY KEY DEFAULT fn_generate_id('scg'),
  user_id             TEXT         NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id           TEXT         NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  enrollment_id       TEXT         NOT NULL REFERENCES enrollments(id) ON DELETE CASCADE,
  overall_score       NUMERIC(5,2) NOT NULL DEFAULT 0,
  letter_grade        VARCHAR(5),
  gpa_equivalent      NUMERIC(3,1),
  passed              BOOLEAN      NOT NULL DEFAULT FALSE,
  quiz_score          NUMERIC(5,2) NOT NULL DEFAULT 0,
  assignment_score    NUMERIC(5,2) NOT NULL DEFAULT 0,
  participation_score NUMERIC(5,2) NOT NULL DEFAULT 0,
  final_exam_score    NUMERIC(5,2),
  rank                INT,
  percentile          NUMERIC(5,2),
  last_computed_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  created_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, course_id)
);

CREATE INDEX idx_scg_course_id     ON student_course_grades(course_id);
CREATE INDEX idx_scg_user_id       ON student_course_grades(user_id);
CREATE INDEX idx_scg_overall_score ON student_course_grades(course_id, overall_score DESC);

CREATE TRIGGER trg_scg_updated_at
  BEFORE UPDATE ON student_course_grades
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 21: CERTIFICATES
-- =============================================================================

CREATE TABLE certificate_templates (
  id            TEXT         PRIMARY KEY DEFAULT fn_generate_id('ctpl'),
  name          VARCHAR(255) NOT NULL,
  description   TEXT,
  html_template TEXT         NOT NULL,
  variables     TEXT[]       NOT NULL DEFAULT '{}',
  is_default    BOOLEAN      NOT NULL DEFAULT FALSE,
  orientation   VARCHAR(20)  NOT NULL DEFAULT 'landscape',
  paper_size    VARCHAR(20)  NOT NULL DEFAULT 'A4',
  preview_url   TEXT,
  is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
  created_by    TEXT         NOT NULL REFERENCES users(id),
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cert_templates_is_default ON certificate_templates(is_default) WHERE is_default = TRUE;
CREATE INDEX idx_cert_templates_is_active  ON certificate_templates(is_active)  WHERE is_active  = TRUE;

CREATE TRIGGER trg_cert_templates_updated_at
  BEFORE UPDATE ON certificate_templates
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE certificates (
  id                 TEXT        PRIMARY KEY DEFAULT fn_generate_id('cert'),
  certificate_number VARCHAR(60) UNIQUE NOT NULL,
  user_id            TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  course_id          TEXT        NOT NULL REFERENCES courses(id),
  enrollment_id      TEXT        REFERENCES enrollments(id),
  template_id        TEXT        REFERENCES certificate_templates(id),
  score              NUMERIC(5,2),
  letter_grade       VARCHAR(5),
  pdf_url            TEXT,
  image_url          TEXT,
  verify_url         TEXT,
  issued_by          TEXT        REFERENCES users(id),
  issued_at          TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  expires_at         TIMESTAMPTZ,
  revoked_at         TIMESTAMPTZ,
  revoke_reason      TEXT,
  custom_note        TEXT,
  metadata           JSONB       NOT NULL DEFAULT '{}',

  UNIQUE(user_id, course_id)
);

CREATE INDEX idx_certificates_user_id   ON certificates(user_id);
CREATE INDEX idx_certificates_course_id ON certificates(course_id);
CREATE INDEX idx_certificates_number    ON certificates(certificate_number);
CREATE INDEX idx_certificates_issued_at ON certificates(issued_at DESC);

-- =============================================================================
-- SECTION 22: COMMENTS & DISCUSSIONS
-- =============================================================================

CREATE TABLE comments (
  id                     TEXT        PRIMARY KEY DEFAULT fn_generate_id('cmt'),
  topic_id               TEXT        NOT NULL REFERENCES topics(id) ON DELETE CASCADE,
  user_id                TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  parent_id              TEXT        REFERENCES comments(id) ON DELETE CASCADE,
  content                TEXT        NOT NULL,
  timestamp_seconds      INT,
  is_pinned              BOOLEAN     NOT NULL DEFAULT FALSE,
  is_instructor_response BOOLEAN     NOT NULL DEFAULT FALSE,
  is_deleted             BOOLEAN     NOT NULL DEFAULT FALSE,
  deleted_at             TIMESTAMPTZ,
  deleted_by             TEXT        REFERENCES users(id),
  like_count             INT         NOT NULL DEFAULT 0,
  reply_count            INT         NOT NULL DEFAULT 0,
  mention_user_ids       TEXT[]      NOT NULL DEFAULT '{}',
  created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  CONSTRAINT chk_comments_content_not_empty CHECK (LENGTH(TRIM(content)) > 0)
);

CREATE INDEX idx_comments_topic_id   ON comments(topic_id)            WHERE is_deleted = FALSE;
CREATE INDEX idx_comments_user_id    ON comments(user_id);
CREATE INDEX idx_comments_parent_id  ON comments(parent_id)           WHERE parent_id IS NOT NULL;
CREATE INDEX idx_comments_is_pinned  ON comments(topic_id, is_pinned) WHERE is_pinned = TRUE;
CREATE INDEX idx_comments_created_at ON comments(topic_id, created_at DESC);

CREATE TRIGGER trg_comments_updated_at
  BEFORE UPDATE ON comments
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TRIGGER trg_comments_reply_count
  AFTER INSERT OR DELETE ON comments
  FOR EACH ROW EXECUTE FUNCTION fn_update_comment_reply_count();

-- =============================================================================
-- SECTION 23: LIKES & REACTIONS
-- =============================================================================

CREATE TABLE likes (
  id            TEXT               PRIMARY KEY DEFAULT fn_generate_id('lk'),
  user_id       TEXT               NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  resource_type resource_type_enum NOT NULL,
  resource_id   TEXT               NOT NULL,
  created_at    TIMESTAMPTZ        NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, resource_type, resource_id)
);

CREATE INDEX idx_likes_user_id  ON likes(user_id);
CREATE INDEX idx_likes_resource ON likes(resource_type, resource_id);

CREATE TRIGGER trg_likes_count_sync
  AFTER INSERT OR DELETE ON likes
  FOR EACH ROW EXECUTE FUNCTION fn_update_like_count();

-- =============================================================================
-- SECTION 24: BOOKMARKS
-- =============================================================================

CREATE TABLE bookmarks (
  id            TEXT               PRIMARY KEY DEFAULT fn_generate_id('bkm'),
  user_id       TEXT               NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  resource_type resource_type_enum NOT NULL,
  resource_id   TEXT               NOT NULL,
  note          TEXT,
  created_at    TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ        NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, resource_type, resource_id)
);

CREATE INDEX idx_bookmarks_user_id  ON bookmarks(user_id);
CREATE INDEX idx_bookmarks_resource ON bookmarks(resource_type, resource_id);

CREATE TRIGGER trg_bookmarks_updated_at
  BEFORE UPDATE ON bookmarks
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 25: REVIEWS & RATINGS
-- =============================================================================

CREATE TABLE reviews (
  id                     TEXT        PRIMARY KEY DEFAULT fn_generate_id('rev'),
  course_id              TEXT        NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  user_id                TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  rating                 INT         NOT NULL,
  title                  VARCHAR(255),
  body                   TEXT,
  pros                   TEXT[]      NOT NULL DEFAULT '{}',
  cons                   TEXT[]      NOT NULL DEFAULT '{}',
  helpful_count          INT         NOT NULL DEFAULT 0,
  is_verified_purchase   BOOLEAN     NOT NULL DEFAULT FALSE,
  is_featured            BOOLEAN     NOT NULL DEFAULT FALSE,
  is_deleted             BOOLEAN     NOT NULL DEFAULT FALSE,
  deleted_at             TIMESTAMPTZ,
  instructor_response    TEXT,
  instructor_response_at TIMESTAMPTZ,
  created_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at             TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  UNIQUE(course_id, user_id),
  CONSTRAINT chk_reviews_rating CHECK (rating >= 1 AND rating <= 5)
);

CREATE INDEX idx_reviews_course_id ON reviews(course_id) WHERE is_deleted = FALSE;
CREATE INDEX idx_reviews_user_id   ON reviews(user_id);
CREATE INDEX idx_reviews_rating    ON reviews(course_id, rating);
CREATE INDEX idx_reviews_helpful   ON reviews(course_id, helpful_count DESC);

CREATE TRIGGER trg_reviews_updated_at
  BEFORE UPDATE ON reviews
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE OR REPLACE FUNCTION fn_review_rating_sync()
RETURNS TRIGGER AS $$
DECLARE
  v_course_id TEXT;
BEGIN
  v_course_id := COALESCE(NEW.course_id, OLD.course_id);
  UPDATE courses
  SET
    rating_avg   = (SELECT COALESCE(ROUND(AVG(rating)::NUMERIC, 2), 0) FROM reviews WHERE course_id = v_course_id AND is_deleted = FALSE),
    rating_count = (SELECT COUNT(*) FROM reviews WHERE course_id = v_course_id AND is_deleted = FALSE)
  WHERE id = v_course_id;
  RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_reviews_rating_sync
  AFTER INSERT OR UPDATE OR DELETE ON reviews
  FOR EACH ROW EXECUTE FUNCTION fn_review_rating_sync();

-- =============================================================================
-- SECTION 26: NOTIFICATIONS
-- FIX BUG 4: PRIMARY KEY includes partition key (id, created_at)
-- =============================================================================

CREATE TABLE notifications (
  id              TEXT                      NOT NULL DEFAULT fn_generate_id('notif'),
  user_id         TEXT                      NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  type            VARCHAR(60)               NOT NULL,
  title           VARCHAR(255)              NOT NULL,
  body            TEXT                      NOT NULL,
  data            JSONB                     NOT NULL DEFAULT '{}',
  action_url      TEXT,
  channel         notification_channel_enum NOT NULL DEFAULT 'in_app',
  is_read         BOOLEAN                   NOT NULL DEFAULT FALSE,
  read_at         TIMESTAMPTZ,
  sent_at         TIMESTAMPTZ,
  delivery_status VARCHAR(30)               NOT NULL DEFAULT 'pending',
  created_at      TIMESTAMPTZ               NOT NULL DEFAULT NOW(),

  PRIMARY KEY (id, created_at)  -- FIX BUG 4
) PARTITION BY RANGE (created_at);

CREATE TABLE notifications_2025_q1 PARTITION OF notifications FOR VALUES FROM ('2025-01-01') TO ('2025-04-01');
CREATE TABLE notifications_2025_q2 PARTITION OF notifications FOR VALUES FROM ('2025-04-01') TO ('2025-07-01');
CREATE TABLE notifications_2025_q3 PARTITION OF notifications FOR VALUES FROM ('2025-07-01') TO ('2025-10-01');
CREATE TABLE notifications_2025_q4 PARTITION OF notifications FOR VALUES FROM ('2025-10-01') TO ('2026-01-01');
CREATE TABLE notifications_2026_q1 PARTITION OF notifications FOR VALUES FROM ('2026-01-01') TO ('2026-04-01');
CREATE TABLE notifications_2026_q2 PARTITION OF notifications FOR VALUES FROM ('2026-04-01') TO ('2026-07-01');
CREATE TABLE notifications_2026_q3 PARTITION OF notifications FOR VALUES FROM ('2026-07-01') TO ('2026-10-01');
CREATE TABLE notifications_2026_q4 PARTITION OF notifications FOR VALUES FROM ('2026-10-01') TO ('2027-01-01');
CREATE TABLE notifications_default PARTITION OF notifications DEFAULT;

CREATE INDEX idx_notifications_user_id ON notifications(user_id, created_at DESC);
CREATE INDEX idx_notifications_is_read ON notifications(user_id, is_read) WHERE is_read = FALSE;
CREATE INDEX idx_notifications_type    ON notifications(type);

CREATE TABLE notification_preferences (
  id          TEXT        PRIMARY KEY DEFAULT fn_generate_id('np'),
  user_id     TEXT        UNIQUE NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  channels    JSONB       NOT NULL DEFAULT '{
    "email": {"enabled": true, "types": ["grade", "achievement", "payment", "system", "subscription"]},
    "push":  {"enabled": true, "types": ["comment_reply", "grade", "achievement", "announcement"]},
    "in_app":{"enabled": true, "types": ["all"]}
  }',
  quiet_hours JSONB       NOT NULL DEFAULT '{
    "enabled": false, "start_time": "22:00", "end_time": "07:00", "timezone": "Asia/Jakarta"
  }',
  created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_np_updated_at
  BEFORE UPDATE ON notification_preferences
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE notification_broadcasts (
  id               TEXT         PRIMARY KEY DEFAULT fn_generate_id('nb'),
  created_by       TEXT         NOT NULL REFERENCES users(id),
  title            VARCHAR(255) NOT NULL,
  body             TEXT         NOT NULL,
  type             VARCHAR(60)  NOT NULL DEFAULT 'announcement',
  target_type      VARCHAR(30)  NOT NULL DEFAULT 'all',
  target_config    JSONB        NOT NULL DEFAULT '{}',
  action_url       TEXT,
  channels         TEXT[]       NOT NULL DEFAULT '{"in_app"}',
  status           VARCHAR(30)  NOT NULL DEFAULT 'draft',
  schedule_at      TIMESTAMPTZ,
  sent_at          TIMESTAMPTZ,
  total_recipients INT          NOT NULL DEFAULT 0,
  total_delivered  INT          NOT NULL DEFAULT 0,
  created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_nb_updated_at
  BEFORE UPDATE ON notification_broadcasts
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 27: GAMIFICATION — BADGES, XP, STREAKS
-- =============================================================================

CREATE TABLE badges (
  id          TEXT              PRIMARY KEY DEFAULT fn_generate_id('bdg'),
  name        VARCHAR(255)      NOT NULL,
  description TEXT              NOT NULL,
  icon_url    TEXT              NOT NULL,
  xp_reward   INT               NOT NULL DEFAULT 0,
  criteria    JSONB             NOT NULL DEFAULT '{}',
  rarity      badge_rarity_enum NOT NULL DEFAULT 'common',
  category    VARCHAR(50)       NOT NULL DEFAULT 'general',
  is_active   BOOLEAN           NOT NULL DEFAULT TRUE,
  sort_order  INT               NOT NULL DEFAULT 0,
  created_at  TIMESTAMPTZ       NOT NULL DEFAULT NOW(),
  updated_at  TIMESTAMPTZ       NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_badges_is_active ON badges(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_badges_category  ON badges(category);

CREATE TRIGGER trg_badges_updated_at
  BEFORE UPDATE ON badges
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

INSERT INTO badges (id, name, description, icon_url, xp_reward, rarity, category, criteria) VALUES
('bdg_first_login',    'First Step',       'Login for the first time',                  '/badges/first_step.png',  10,   'common',    'onboarding',  '{"type": "login_count", "threshold": 1}'),
('bdg_first_enroll',   'Enrolled!',        'Enroll in your first course',               '/badges/enrolled.png',    25,   'common',    'onboarding',  '{"type": "enrollment_count", "threshold": 1}'),
('bdg_first_complete', 'Course Graduate',  'Complete your first course',                '/badges/graduate.png',    200,  'uncommon',  'completion',  '{"type": "course_completion_count", "threshold": 1}'),
('bdg_quiz_master',    'Quiz Master',      'Pass 10 quizzes with a score >= 90%',       '/badges/quiz_master.png', 500,  'rare',      'quiz',        '{"type": "quiz_pass_count", "threshold": 10, "min_score_percent": 90}'),
('bdg_streak_7',       'Week Warrior',     'Maintain a 7-day learning streak',          '/badges/streak_7.png',    100,  'uncommon',  'streak',      '{"type": "streak_days", "threshold": 7}'),
('bdg_streak_30',      'Monthly Legend',   'Maintain a 30-day learning streak',         '/badges/streak_30.png',   500,  'epic',      'streak',      '{"type": "streak_days", "threshold": 30}'),
('bdg_5_certs',        'Certified Pro',    'Earn 5 certificates',                       '/badges/cert_pro.png',    750,  'epic',      'certificate', '{"type": "certificate_count", "threshold": 5}'),
('bdg_perfect_quiz',   'Perfectionist',    'Get 100% on a quiz',                        '/badges/perfect.png',     200,  'rare',      'quiz',        '{"type": "quiz_perfect_score", "count": 1}'),
('bdg_10_courses',     'Knowledge Seeker', 'Complete 10 courses',                       '/badges/seeker.png',      1000, 'legendary', 'completion',  '{"type": "course_completion_count", "threshold": 10}'),
('bdg_helpful',        'Helpful Learner',  'Receive 10 likes on your comments',         '/badges/helpful.png',     100,  'uncommon',  'community',   '{"type": "comment_likes_received", "threshold": 10}');

CREATE TABLE user_badges (
  id         TEXT        PRIMARY KEY DEFAULT fn_generate_id('ub'),
  user_id    TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  badge_id   TEXT        NOT NULL REFERENCES badges(id),
  xp_awarded INT         NOT NULL DEFAULT 0,
  earned_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  UNIQUE(user_id, badge_id)
);

CREATE INDEX idx_user_badges_user_id  ON user_badges(user_id);
CREATE INDEX idx_user_badges_badge_id ON user_badges(badge_id);

-- =============================================================================
-- SECTION 28: XP HISTORY
-- FIX BUG 5: PRIMARY KEY includes partition key (id, earned_at)
-- =============================================================================

CREATE TABLE xp_history (
  id          TEXT        NOT NULL DEFAULT fn_generate_id('xph'),
  user_id     TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  xp          INT         NOT NULL,
  source      VARCHAR(60) NOT NULL,
  description TEXT        NOT NULL,
  ref_id      TEXT,
  earned_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),

  PRIMARY KEY (id, earned_at)  -- FIX BUG 5
) PARTITION BY RANGE (earned_at);

CREATE TABLE xp_history_2025_q1 PARTITION OF xp_history FOR VALUES FROM ('2025-01-01') TO ('2025-04-01');
CREATE TABLE xp_history_2025_q2 PARTITION OF xp_history FOR VALUES FROM ('2025-04-01') TO ('2025-07-01');
CREATE TABLE xp_history_2025_q3 PARTITION OF xp_history FOR VALUES FROM ('2025-07-01') TO ('2025-10-01');
CREATE TABLE xp_history_2025_q4 PARTITION OF xp_history FOR VALUES FROM ('2025-10-01') TO ('2026-01-01');
CREATE TABLE xp_history_2026_q1 PARTITION OF xp_history FOR VALUES FROM ('2026-01-01') TO ('2026-04-01');
CREATE TABLE xp_history_2026_q2 PARTITION OF xp_history FOR VALUES FROM ('2026-04-01') TO ('2026-07-01');
CREATE TABLE xp_history_2026_q3 PARTITION OF xp_history FOR VALUES FROM ('2026-07-01') TO ('2026-10-01');
CREATE TABLE xp_history_2026_q4 PARTITION OF xp_history FOR VALUES FROM ('2026-10-01') TO ('2027-01-01');
CREATE TABLE xp_history_default PARTITION OF xp_history DEFAULT;

CREATE INDEX idx_xp_history_user_id ON xp_history(user_id, earned_at DESC);
CREATE INDEX idx_xp_history_source  ON xp_history(source);

-- =============================================================================
-- SECTION 29: LEADERBOARD
-- =============================================================================

CREATE TABLE leaderboard_snapshots (
  id          BIGSERIAL   PRIMARY KEY,
  type        VARCHAR(30) NOT NULL,
  period      VARCHAR(20) NOT NULL,
  period_key  VARCHAR(10) NOT NULL,
  user_id     TEXT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  score       BIGINT      NOT NULL DEFAULT 0,
  rank        INT         NOT NULL,
  context_id  TEXT,
  computed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE UNIQUE INDEX idx_leaderboard_unique ON leaderboard_snapshots(type, period, period_key, user_id, COALESCE(context_id, ''));
CREATE INDEX idx_leaderboard_rank    ON leaderboard_snapshots(type, period, period_key, rank);
CREATE INDEX idx_leaderboard_user_id ON leaderboard_snapshots(user_id);

-- =============================================================================
-- SECTION 30: REPORTS & MODERATION
-- =============================================================================

CREATE TABLE reports (
  id              TEXT               PRIMARY KEY DEFAULT fn_generate_id('rpt'),
  reporter_id     TEXT               NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  resource_type   resource_type_enum NOT NULL,
  resource_id     TEXT               NOT NULL,
  reason          report_reason_enum NOT NULL,
  description     TEXT,
  status          report_status_enum NOT NULL DEFAULT 'pending',
  priority        VARCHAR(20)        NOT NULL DEFAULT 'normal',
  resolved_by     TEXT               REFERENCES users(id),
  resolution_note TEXT,
  action_taken    VARCHAR(50),
  resolved_at     TIMESTAMPTZ,
  created_at      TIMESTAMPTZ        NOT NULL DEFAULT NOW(),
  updated_at      TIMESTAMPTZ        NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_reports_status      ON reports(status);
CREATE INDEX idx_reports_resource    ON reports(resource_type, resource_id);
CREATE INDEX idx_reports_reporter_id ON reports(reporter_id);
CREATE INDEX idx_reports_created_at  ON reports(created_at DESC);

CREATE TRIGGER trg_reports_updated_at
  BEFORE UPDATE ON reports
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE moderation_actions (
  id           TEXT        PRIMARY KEY DEFAULT fn_generate_id('mod'),
  moderator_id TEXT        NOT NULL REFERENCES users(id),
  report_id    TEXT        REFERENCES reports(id),
  action       VARCHAR(50) NOT NULL,
  target_type  VARCHAR(50) NOT NULL,
  target_id    TEXT        NOT NULL,
  reason       TEXT,
  notes        TEXT,
  created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_mod_actions_moderator_id ON moderation_actions(moderator_id);
CREATE INDEX idx_mod_actions_target       ON moderation_actions(target_type, target_id);

-- =============================================================================
-- SECTION 31: AUDIT LOG
-- FIX BUG 6: BIGSERIAL cannot be used on partitioned table;
--            replaced with sequence + BIGINT DEFAULT + PRIMARY KEY (id, timestamp)
-- =============================================================================

CREATE SEQUENCE audit_log_id_seq;

CREATE TABLE audit_log (
  id            BIGINT       NOT NULL DEFAULT nextval('audit_log_id_seq'),
  actor_id      TEXT         NOT NULL,
  actor_role    VARCHAR(30)  NOT NULL,
  actor_name    VARCHAR(255),
  action        VARCHAR(100) NOT NULL,
  resource_type VARCHAR(50),
  resource_id   TEXT,
  old_values    JSONB,
  new_values    JSONB,
  metadata      JSONB        NOT NULL DEFAULT '{}',
  ip            VARCHAR(45),
  user_agent    TEXT,
  request_id    TEXT,
  timestamp     TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  PRIMARY KEY (id, timestamp)  -- FIX BUG 6
) PARTITION BY RANGE (timestamp);

CREATE TABLE audit_log_2025_q1 PARTITION OF audit_log FOR VALUES FROM ('2025-01-01') TO ('2025-04-01');
CREATE TABLE audit_log_2025_q2 PARTITION OF audit_log FOR VALUES FROM ('2025-04-01') TO ('2025-07-01');
CREATE TABLE audit_log_2025_q3 PARTITION OF audit_log FOR VALUES FROM ('2025-07-01') TO ('2025-10-01');
CREATE TABLE audit_log_2025_q4 PARTITION OF audit_log FOR VALUES FROM ('2025-10-01') TO ('2026-01-01');
CREATE TABLE audit_log_2026_q1 PARTITION OF audit_log FOR VALUES FROM ('2026-01-01') TO ('2026-04-01');
CREATE TABLE audit_log_2026_q2 PARTITION OF audit_log FOR VALUES FROM ('2026-04-01') TO ('2026-07-01');
CREATE TABLE audit_log_2026_q3 PARTITION OF audit_log FOR VALUES FROM ('2026-07-01') TO ('2026-10-01');
CREATE TABLE audit_log_2026_q4 PARTITION OF audit_log FOR VALUES FROM ('2026-10-01') TO ('2027-01-01');
CREATE TABLE audit_log_default  PARTITION OF audit_log DEFAULT;

CREATE INDEX idx_audit_actor_id ON audit_log(actor_id,     timestamp DESC);
CREATE INDEX idx_audit_action   ON audit_log(action,       timestamp DESC);
CREATE INDEX idx_audit_resource ON audit_log(resource_type, resource_id, timestamp DESC);

-- =============================================================================
-- SECTION 32: WEBHOOKS & INTEGRATIONS
-- FIX BUG 7: webhook_deliveries PRIMARY KEY includes partition key (id, triggered_at)
-- =============================================================================

CREATE TABLE webhooks (
  id                TEXT         PRIMARY KEY DEFAULT fn_generate_id('wh'),
  name              VARCHAR(255) NOT NULL,
  url               TEXT         NOT NULL,
  secret_hash       VARCHAR(255) NOT NULL,
  events            TEXT[]       NOT NULL DEFAULT '{}',
  is_active         BOOLEAN      NOT NULL DEFAULT TRUE,
  timeout_seconds   INT          NOT NULL DEFAULT 30,
  max_retries       INT          NOT NULL DEFAULT 3,
  headers           JSONB        NOT NULL DEFAULT '{}',
  total_deliveries  INT          NOT NULL DEFAULT 0,
  success_count     INT          NOT NULL DEFAULT 0,
  failure_count     INT          NOT NULL DEFAULT 0,
  last_triggered_at TIMESTAMPTZ,
  created_by        TEXT         NOT NULL REFERENCES users(id),
  created_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at        TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_webhooks_is_active ON webhooks(is_active) WHERE is_active = TRUE;
CREATE INDEX idx_webhooks_events    ON webhooks USING GIN (events);

CREATE TRIGGER trg_webhooks_updated_at
  BEFORE UPDATE ON webhooks
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

CREATE TABLE webhook_deliveries (
  id            TEXT                NOT NULL DEFAULT fn_generate_id('whd'),
  webhook_id    TEXT                NOT NULL REFERENCES webhooks(id) ON DELETE CASCADE,
  event         VARCHAR(100)        NOT NULL,
  payload       JSONB               NOT NULL,
  status        webhook_status_enum NOT NULL DEFAULT 'pending',
  http_status   INT,
  response_body TEXT,
  attempt_count INT                 NOT NULL DEFAULT 0,
  next_retry_at TIMESTAMPTZ,
  duration_ms   INT,
  error_message TEXT,
  triggered_at  TIMESTAMPTZ         NOT NULL DEFAULT NOW(),
  completed_at  TIMESTAMPTZ,

  PRIMARY KEY (id, triggered_at)  -- FIX BUG 7
) PARTITION BY RANGE (triggered_at);

CREATE TABLE webhook_deliveries_2025_q1 PARTITION OF webhook_deliveries FOR VALUES FROM ('2025-01-01') TO ('2025-04-01');
CREATE TABLE webhook_deliveries_2025_q2 PARTITION OF webhook_deliveries FOR VALUES FROM ('2025-04-01') TO ('2025-07-01');
CREATE TABLE webhook_deliveries_2025_q3 PARTITION OF webhook_deliveries FOR VALUES FROM ('2025-07-01') TO ('2025-10-01');
CREATE TABLE webhook_deliveries_2025_q4 PARTITION OF webhook_deliveries FOR VALUES FROM ('2025-10-01') TO ('2026-01-01');
CREATE TABLE webhook_deliveries_2026_q1 PARTITION OF webhook_deliveries FOR VALUES FROM ('2026-01-01') TO ('2026-04-01');
CREATE TABLE webhook_deliveries_2026_q2 PARTITION OF webhook_deliveries FOR VALUES FROM ('2026-04-01') TO ('2026-07-01');
CREATE TABLE webhook_deliveries_2026_q3 PARTITION OF webhook_deliveries FOR VALUES FROM ('2026-07-01') TO ('2026-10-01');
CREATE TABLE webhook_deliveries_2026_q4 PARTITION OF webhook_deliveries FOR VALUES FROM ('2026-10-01') TO ('2027-01-01');
CREATE TABLE webhook_deliveries_default PARTITION OF webhook_deliveries DEFAULT;

CREATE INDEX idx_wh_deliveries_webhook_id ON webhook_deliveries(webhook_id, triggered_at DESC);
CREATE INDEX idx_wh_deliveries_status     ON webhook_deliveries(status) WHERE status IN ('pending', 'retrying', 'failed');

-- =============================================================================
-- SECTION 33: SYSTEM SETTINGS & ADMIN CONFIGURATION
-- FIX BUG 12: fn_set_updated_at() trigger added to system_settings
-- =============================================================================

CREATE TABLE system_settings (
  key         VARCHAR(100) PRIMARY KEY,
  value       JSONB        NOT NULL,
  description TEXT,
  category    VARCHAR(50)  NOT NULL DEFAULT 'general',
  is_public   BOOLEAN      NOT NULL DEFAULT FALSE,
  updated_by  TEXT         REFERENCES users(id),
  updated_at  TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

-- FIX BUG 12
CREATE TRIGGER trg_system_settings_updated_at
  BEFORE UPDATE ON system_settings
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

INSERT INTO system_settings (key, value, description, category, is_public) VALUES
('platform.name',                           '"EduPlatform"',                  'Platform display name',                 'platform',     TRUE),
('platform.tagline',                        '"Learn. Build. Grow."',           'Platform tagline',                      'platform',     TRUE),
('platform.primary_color',                  '"#10B981"',                       'Primary brand color',                   'platform',     TRUE),
('platform.support_email',                  '"support@lms.com"',               'Support email address',                 'platform',     TRUE),
('platform.default_language',               '"id"',                            'Default platform language',             'platform',     TRUE),
('platform.timezone',                       '"Asia/Jakarta"',                  'Default timezone',                      'platform',     TRUE),
('platform.logo_url',                       '"https://cdn.lms.com/logo.png"',  'Logo URL',                              'platform',     TRUE),
('registration.enabled',                    'true',                            'Allow new user registrations',          'registration', TRUE),
('registration.require_email_verification', 'true',                            'Require email verification',            'registration', FALSE),
('registration.allow_oauth',                'true',                            'Allow OAuth login',                     'registration', TRUE),
('registration.default_role',               '"student"',                       'Default role for new users',            'registration', FALSE),
('registration.default_package',            '"free"',                          'Default package for new users',         'registration', FALSE),
('content.require_course_review',           'true',                            'Courses require review before publish', 'content',      FALSE),
('content.auto_approve_instructors',        'false',                           'Auto-approve instructor accounts',      'content',      FALSE),
('content.max_video_size_gb',               '5',                               'Max video upload size in GB',           'content',      FALSE),
('content.max_document_size_mb',            '50',                              'Max document upload size in MB',        'content',      FALSE),
('gamification.xp_enabled',                 'true',                            'Enable XP system',                      'gamification', TRUE),
('gamification.leaderboard_enabled',        'true',                            'Enable leaderboard',                    'gamification', TRUE),
('gamification.badges_enabled',             'true',                            'Enable badges',                         'gamification', TRUE),
('gamification.streak_enabled',             'true',                            'Enable learning streaks',               'gamification', TRUE),
('payments.currency',                       '"IDR"',                           'Default payment currency',              'payments',     TRUE),
('payments.payment_providers',              '["xendit", "midtrans"]',          'Enabled payment providers',             'payments',     FALSE),
('payments.trial_days',                     '7',                               'Free trial period in days',             'payments',     TRUE),
('payments.vat_percent',                    '11',                              'VAT percentage',                        'payments',     FALSE),
('email.from_name',                         '"EduPlatform"',                   'Email from name',                       'email',        FALSE),
('email.from_email',                        '"noreply@lms.com"',               'Email from address',                    'email',        FALSE),
('email.provider',                          '"sendgrid"',                      'Email provider',                        'email',        FALSE),
('security.max_login_attempts',             '5',                               'Max login attempts before lock',        'security',     FALSE),
('security.login_lockout_minutes',          '15',                              'Login lockout duration in minutes',     'security',     FALSE),
('security.session_timeout_hours',          '24',                              'Session timeout in hours',              'security',     FALSE),
('security.jwt_access_expiry_min',          '60',                              'JWT access token expiry minutes',       'security',     FALSE),
('security.jwt_refresh_expiry_days',        '30',                              'JWT refresh token expiry days',         'security',     FALSE);

-- Feature Flags
CREATE TABLE feature_flags (
  id               TEXT         PRIMARY KEY DEFAULT fn_generate_id('ff'),
  key              VARCHAR(100) UNIQUE NOT NULL,
  name             VARCHAR(255) NOT NULL,
  description      TEXT,
  is_enabled       BOOLEAN      NOT NULL DEFAULT FALSE,
  rollout_percent  INT          NOT NULL DEFAULT 0,
  allowed_roles    TEXT[]       NOT NULL DEFAULT '{}',
  allowed_packages TEXT[]       NOT NULL DEFAULT '{}',
  allowed_user_ids TEXT[]       NOT NULL DEFAULT '{}',
  metadata         JSONB        NOT NULL DEFAULT '{}',
  updated_by       TEXT         REFERENCES users(id),
  created_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at       TIMESTAMPTZ  NOT NULL DEFAULT NOW(),

  CONSTRAINT chk_ff_rollout CHECK (rollout_percent >= 0 AND rollout_percent <= 100)
);

CREATE INDEX idx_feature_flags_key        ON feature_flags(key);
CREATE INDEX idx_feature_flags_is_enabled ON feature_flags(is_enabled) WHERE is_enabled = TRUE;

CREATE TRIGGER trg_feature_flags_updated_at
  BEFORE UPDATE ON feature_flags
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

INSERT INTO feature_flags (key, name, description, is_enabled, rollout_percent, allowed_packages) VALUES
('ai_recommendations', 'AI Recommendations',  'Personalized AI-powered course recommendations', TRUE,  100, '{"pro", "enterprise"}'),
('offline_access',     'Offline Access',       'Download content for offline viewing',           TRUE,  100, '{"enterprise"}'),
('api_access',         'API Access',           'External API access for integrations',           TRUE,  100, '{"enterprise"}'),
('4k_video',           '4K Video Quality',     'Stream videos in 4K resolution',                 TRUE,  100, '{"enterprise"}'),
('team_management',    'Team Management',      'Manage teams and group enrollments',             TRUE,  100, '{"enterprise"}'),
('custom_branding',    'Custom Branding',      'Custom logo and color scheme',                   TRUE,  100, '{"enterprise"}'),
('sso',                'Single Sign-On',       'SAML/OIDC SSO integration',                      TRUE,  100, '{"enterprise"}'),
('analytics_export',   'Analytics Export',     'Export analytics data to CSV/Excel',             TRUE,  100, '{"pro", "enterprise"}'),
('ai_grading_assist',  'AI Grading Assistant', 'AI-powered essay grading suggestions',           FALSE, 10,  '{"enterprise"}');

-- Email Templates
CREATE TABLE email_templates (
  id         TEXT         PRIMARY KEY DEFAULT fn_generate_id('etpl'),
  key        VARCHAR(100) UNIQUE NOT NULL,
  name       VARCHAR(255) NOT NULL,
  subject    TEXT         NOT NULL,
  html_body  TEXT         NOT NULL,
  text_body  TEXT,
  variables  TEXT[]       NOT NULL DEFAULT '{}',
  is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
  updated_by TEXT         REFERENCES users(id),
  created_at TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE TRIGGER trg_email_templates_updated_at
  BEFORE UPDATE ON email_templates
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

INSERT INTO email_templates (key, name, subject, html_body, variables) VALUES
('welcome',                 'Welcome Email',              'Selamat datang di EduPlatform, {{name}}!',                   '<h1>Halo, {{name}}!</h1><p>Selamat datang...</p>',                   '{"name", "email", "login_url"}'),
('email_verification',      'Email Verification',         'Verifikasi email kamu — EduPlatform',                        '<p>Klik link berikut: {{verify_url}}</p>',                           '{"name", "verify_url", "expires_in"}'),
('password_reset',          'Password Reset',             'Reset password — EduPlatform',                               '<p>Reset password: {{reset_url}}</p>',                               '{"name", "reset_url", "expires_in"}'),
('enrollment_confirmation', 'Enrollment Confirmation',    'Kamu berhasil mendaftar ke {{course_title}}!',               '<p>Selamat! Kamu terdaftar di {{course_title}}.</p>',                 '{"name", "course_title", "course_url", "instructor_name"}'),
('quiz_results',            'Quiz Results',               'Hasil quiz: {{quiz_title}} — {{score}}%',                    '<p>Skor kamu: {{score}}%. Status: {{status}}.</p>',                  '{"name", "quiz_title", "score", "status", "course_url"}'),
('assignment_graded',       'Assignment Graded',          'Tugasmu telah dinilai: {{assignment_title}}',                '<p>Nilai: {{score}}/{{max_score}}. Feedback: {{feedback}}</p>',      '{"name", "assignment_title", "score", "max_score", "feedback", "course_url"}'),
('certificate_issued',      'Certificate Issued',         'Selamat! Sertifikat {{course_title}} siap diunduh',          '<p>Unduh sertifikatmu: {{certificate_url}}</p>',                     '{"name", "course_title", "certificate_url", "verify_url"}'),
('subscription_created',    'Subscription Created',       'Langganan {{package_name}} aktif!',                          '<p>Langgananmu aktif hingga {{expires_at}}.</p>',                    '{"name", "package_name", "expires_at", "amount", "invoice_url"}'),
('subscription_expiring',   'Subscription Expiring',      'Langgananmu akan berakhir dalam {{days_remaining}} hari',    '<p>Perpanjang sekarang: {{renew_url}}</p>',                          '{"name", "package_name", "expires_at", "days_remaining", "renew_url"}'),
('subscription_cancelled',  'Subscription Cancelled',     'Langgananmu telah dibatalkan',                               '<p>Akses aktif hingga {{access_until}}.</p>',                        '{"name", "package_name", "access_until"}'),
('new_comment_reply',       'New Comment Reply',          '{{replier_name}} membalas komentar kamu',                    '<p>{{replier_name}} membalas: "{{reply_preview}}"</p>',              '{"name", "replier_name", "reply_preview", "topic_url"}'),
('course_published',        'Course Published',           'Kursus kamu "{{course_title}}" sudah dipublikasikan!',       '<p>Kursusmu sudah live! {{course_url}}</p>',                         '{"name", "course_title", "course_url"}'),
('announcement',            'Announcement',               '{{title}}',                                                  '<h1>{{title}}</h1><p>{{body}}</p>',                                  '{"name", "title", "body", "action_url"}'),
('payment_failed',          'Payment Failed',             'Pembayaran gagal — {{package_name}}',                        '<p>Pembayaran kamu gagal. Coba lagi: {{retry_url}}</p>',             '{"name", "package_name", "amount", "retry_url"}'),
('new_review',              'New Course Review',          '{{student_name}} memberikan ulasan untuk {{course_title}}',  '<p>Rating: {{rating}}/5. Ulasan: {{review_body}}</p>',               '{"instructor_name", "student_name", "course_title", "rating", "review_body", "course_url"}');

-- Announcements
CREATE TABLE announcements (
  id            TEXT         PRIMARY KEY DEFAULT fn_generate_id('ann'),
  title         VARCHAR(500) NOT NULL,
  body          TEXT         NOT NULL,
  type          VARCHAR(30)  NOT NULL DEFAULT 'info',
  target_type   VARCHAR(30)  NOT NULL DEFAULT 'all',
  target_config JSONB        NOT NULL DEFAULT '{}',
  action_url    TEXT,
  is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
  is_pinned     BOOLEAN      NOT NULL DEFAULT FALSE,
  published_at  TIMESTAMPTZ,
  expires_at    TIMESTAMPTZ,
  created_by    TEXT         NOT NULL REFERENCES users(id),
  created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
  updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_announcements_is_active ON announcements(is_active, published_at) WHERE is_active = TRUE;
CREATE INDEX idx_announcements_is_pinned ON announcements(is_pinned) WHERE is_pinned = TRUE;

CREATE TRIGGER trg_announcements_updated_at
  BEFORE UPDATE ON announcements
  FOR EACH ROW EXECUTE FUNCTION fn_set_updated_at();

-- =============================================================================
-- SECTION 34: ANALYTICS AGGREGATION TABLES
-- =============================================================================

CREATE TABLE analytics_daily_platform (
  id                     BIGSERIAL     PRIMARY KEY,
  date                   DATE          UNIQUE NOT NULL,
  total_users            INT           NOT NULL DEFAULT 0,
  new_users              INT           NOT NULL DEFAULT 0,
  active_users           INT           NOT NULL DEFAULT 0,
  new_subscriptions      INT           NOT NULL DEFAULT 0,
  active_subscriptions   INT           NOT NULL DEFAULT 0,
  churned_subscriptions  INT           NOT NULL DEFAULT 0,
  revenue                BIGINT        NOT NULL DEFAULT 0,
  new_enrollments        INT           NOT NULL DEFAULT 0,
  course_completions     INT           NOT NULL DEFAULT 0,
  video_hours_watched    NUMERIC(12,2) NOT NULL DEFAULT 0,
  quiz_attempts          INT           NOT NULL DEFAULT 0,
  assignment_submissions INT           NOT NULL DEFAULT 0,
  certificates_issued    INT           NOT NULL DEFAULT 0,
  comments_posted        INT           NOT NULL DEFAULT 0,
  by_package             JSONB         NOT NULL DEFAULT '{}',
  computed_at            TIMESTAMPTZ   NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_adp_date ON analytics_daily_platform(date DESC);

CREATE TABLE analytics_daily_course (
  id                  BIGSERIAL     PRIMARY KEY,
  date                DATE          NOT NULL,
  course_id           TEXT          NOT NULL REFERENCES courses(id) ON DELETE CASCADE,
  new_enrollments     INT           NOT NULL DEFAULT 0,
  completions         INT           NOT NULL DEFAULT 0,
  video_hours_watched NUMERIC(10,2) NOT NULL DEFAULT 0,
  quiz_attempts       INT           NOT NULL DEFAULT 0,
  quiz_pass_rate      NUMERIC(5,2)  NOT NULL DEFAULT 0,
  avg_progress        NUMERIC(5,2)  NOT NULL DEFAULT 0,
  revenue             BIGINT        NOT NULL DEFAULT 0,
  new_reviews         INT           NOT NULL DEFAULT 0,
  avg_rating          NUMERIC(3,2)  NOT NULL DEFAULT 0,
  computed_at         TIMESTAMPTZ   NOT NULL DEFAULT NOW(),

  UNIQUE(date, course_id)
);

CREATE INDEX idx_adc_date_course ON analytics_daily_course(date DESC, course_id);
CREATE INDEX idx_adc_course_id   ON analytics_daily_course(course_id);

CREATE TABLE analytics_quiz_questions (
  id                   BIGSERIAL    PRIMARY KEY,
  question_id          TEXT         UNIQUE NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  quiz_id              TEXT         NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
  total_answers        INT          NOT NULL DEFAULT 0,
  correct_count        INT          NOT NULL DEFAULT 0,
  correct_rate         NUMERIC(5,2) NOT NULL DEFAULT 0,
  avg_time_seconds     NUMERIC(8,2) NOT NULL DEFAULT 0,
  option_distribution  JSONB        NOT NULL DEFAULT '{}',
  discrimination_index NUMERIC(5,3),
  computed_at          TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_aqq_quiz_id ON analytics_quiz_questions(quiz_id);

-- =============================================================================
-- SECTION 35: STORED PROCEDURES
-- =============================================================================

CREATE OR REPLACE FUNCTION fn_get_allowed_quality(p_user_id TEXT)
RETURNS TEXT AS $$
DECLARE
  v_quality TEXT;
BEGIN
  SELECT (p.limits->>'video_quality')
  INTO v_quality
  FROM subscriptions s
  JOIN packages p ON p.id = s.package_id
  WHERE s.user_id = p_user_id
    AND s.status = 'active'
    AND (s.expires_at IS NULL OR s.expires_at > NOW())
  ORDER BY p.sort_order DESC
  LIMIT 1;

  RETURN COALESCE(v_quality, '480p');
END;
$$ LANGUAGE plpgsql STABLE;

-- FIX BUG 13: declared v_is_free separately; eliminated duplicate SELECT
CREATE OR REPLACE FUNCTION fn_can_enroll(p_user_id TEXT, p_course_id TEXT)
RETURNS JSONB AS $$
DECLARE
  v_required_packages   TEXT[];
  v_is_free             BOOLEAN;   -- FIX BUG 13
  v_user_package        TEXT;
  v_current_enrollments INT;
  v_max_courses         INT;
BEGIN
  SELECT required_packages, is_free
  INTO   v_required_packages, v_is_free
  FROM   courses
  WHERE  id = p_course_id;

  IF v_is_free THEN
    RETURN '{"allowed": true}'::JSONB;
  END IF;

  SELECT p.id, (p.limits->>'max_courses')::INT
  INTO v_user_package, v_max_courses
  FROM subscriptions s
  JOIN packages p ON p.id = s.package_id
  WHERE s.user_id = p_user_id
    AND s.status = 'active'
    AND (s.expires_at IS NULL OR s.expires_at > NOW())
  ORDER BY p.sort_order DESC
  LIMIT 1;

  IF v_user_package IS NULL THEN
    RETURN jsonb_build_object('allowed', false, 'reason', 'no_subscription', 'required_packages', v_required_packages);
  END IF;

  IF NOT (v_user_package = ANY(v_required_packages)) THEN
    RETURN jsonb_build_object('allowed', false, 'reason', 'package_required',
      'required_packages', v_required_packages, 'user_package', v_user_package);
  END IF;

  IF v_max_courses > 0 THEN
    SELECT COUNT(*) INTO v_current_enrollments
    FROM enrollments
    WHERE user_id = p_user_id AND is_active = TRUE;

    IF v_current_enrollments >= v_max_courses THEN
      RETURN jsonb_build_object('allowed', false, 'reason', 'enrollment_limit_reached', 'limit', v_max_courses);
    END IF;
  END IF;

  RETURN '{"allowed": true}'::JSONB;
END;
$$ LANGUAGE plpgsql STABLE;

CREATE OR REPLACE FUNCTION fn_can_attempt_quiz(p_user_id TEXT, p_quiz_id TEXT)
RETURNS JSONB AS $$
DECLARE
  v_max_attempts     INT;
  v_used_attempts    INT;
  v_pkg_max_attempts INT;
  v_user_package     TEXT;
BEGIN
  SELECT max_attempts INTO v_max_attempts FROM quizzes WHERE id = p_quiz_id;

  SELECT COUNT(*) INTO v_used_attempts
  FROM quiz_attempts
  WHERE user_id = p_user_id AND quiz_id = p_quiz_id
    AND status NOT IN ('expired', 'abandoned');

  SELECT p.id, (p.limits->>'max_quiz_attempts')::INT
  INTO v_user_package, v_pkg_max_attempts
  FROM subscriptions s
  JOIN packages p ON p.id = s.package_id
  WHERE s.user_id = p_user_id AND s.status = 'active'
    AND (s.expires_at IS NULL OR s.expires_at > NOW())
  ORDER BY p.sort_order DESC LIMIT 1;

  IF v_max_attempts > 0 AND v_used_attempts >= v_max_attempts THEN
    RETURN jsonb_build_object('allowed', false, 'reason', 'quiz_attempt_limit_reached',
      'attempts_used', v_used_attempts, 'max_attempts', v_max_attempts);
  END IF;

  IF v_pkg_max_attempts IS NOT NULL AND v_pkg_max_attempts > 0
     AND v_used_attempts >= v_pkg_max_attempts THEN
    RETURN jsonb_build_object('allowed', false, 'reason', 'package_attempt_limit_reached',
      'attempts_used', v_used_attempts, 'package_max_attempts', v_pkg_max_attempts);
  END IF;

  RETURN jsonb_build_object('allowed', true, 'attempts_used', v_used_attempts,
    'attempts_remaining',
    CASE WHEN v_max_attempts = -1 THEN -1 ELSE v_max_attempts - v_used_attempts END);
END;
$$ LANGUAGE plpgsql STABLE;

-- FIX BUG 11: added grading logic for 'ordering' and 'matching' question types
CREATE OR REPLACE FUNCTION fn_auto_grade_attempt(p_attempt_id TEXT)
RETURNS VOID AS $$
DECLARE
  v_quiz_id        TEXT;
  v_total_auto     NUMERIC := 0;
  v_total_possible NUMERIC := 0;
  v_has_manual     BOOLEAN := FALSE;
  v_answer         RECORD;
  v_earned         NUMERIC;
  v_is_correct     BOOLEAN;
BEGIN
  SELECT quiz_id INTO v_quiz_id FROM quiz_attempts WHERE id = p_attempt_id;

  FOR v_answer IN
    SELECT a.*, q.type, q.correct_answer, q.points, q.requires_manual_grading
    FROM answers a
    JOIN questions q ON q.id = a.question_id
    WHERE a.attempt_id = p_attempt_id
  LOOP
    IF v_answer.requires_manual_grading THEN
      v_has_manual     := TRUE;
      v_total_possible := v_total_possible + v_answer.points;
      CONTINUE;
    END IF;

    v_earned     := 0;
    v_is_correct := FALSE;

    CASE v_answer.type
      WHEN 'multiple_choice' THEN
        v_is_correct := (v_answer.answer->>'selected_option') = (v_answer.correct_answer->>'correct_option');
        v_earned     := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      WHEN 'true_false' THEN
        v_is_correct := (v_answer.answer->>'answer') = (v_answer.correct_answer->>'correct');
        v_earned     := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      WHEN 'multi_select' THEN
        v_is_correct := (
          SELECT ARRAY(SELECT jsonb_array_elements_text(v_answer.answer->'selected_options') ORDER BY 1)
              =  ARRAY(SELECT jsonb_array_elements_text(v_answer.correct_answer->'correct_options') ORDER BY 1)
        );
        v_earned := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      WHEN 'short_answer' THEN
        v_is_correct := EXISTS (
          SELECT 1 FROM jsonb_array_elements_text(v_answer.correct_answer->'accepted_answers') ans
          WHERE LOWER(TRIM(ans)) = LOWER(TRIM(v_answer.answer->>'text'))
        );
        v_earned := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      WHEN 'fill_blank' THEN
        v_is_correct := EXISTS (
          SELECT 1 FROM jsonb_array_elements_text(v_answer.correct_answer->'accepted_answers') ans
          WHERE LOWER(TRIM(ans)) = LOWER(TRIM(v_answer.answer->>'text'))
        );
        v_earned := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      -- FIX BUG 11: ordering — correct if submitted order exactly matches correct_order array
      WHEN 'ordering' THEN
        v_is_correct := (
          SELECT ARRAY(SELECT jsonb_array_elements_text(v_answer.answer->'order'))
              =  ARRAY(SELECT jsonb_array_elements_text(v_answer.correct_answer->'correct_order'))
        );
        v_earned := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      -- FIX BUG 11: matching — correct if every submitted pair matches expected pairs
      WHEN 'matching' THEN
        v_is_correct := (
          SELECT COUNT(*) = jsonb_array_length(v_answer.correct_answer->'pairs')
          FROM (
            SELECT jsonb_array_elements(v_answer.answer->'pairs') AS submitted_pair
          ) sp
          WHERE EXISTS (
            SELECT 1 FROM jsonb_array_elements(v_answer.correct_answer->'pairs') cp
            WHERE cp->>'left'  = sp.submitted_pair->>'left'
              AND cp->>'right' = sp.submitted_pair->>'right'
          )
        );
        v_earned := CASE WHEN v_is_correct THEN v_answer.points ELSE 0 END;

      ELSE
        -- essay and any unknown types: requires manual grading
        v_has_manual     := TRUE;
        v_total_possible := v_total_possible + v_answer.points;
        CONTINUE;
    END CASE;

    UPDATE answers SET
      is_correct    = v_is_correct,
      points_earned = v_earned,
      points_max    = v_answer.points
    WHERE id = v_answer.id;

    v_total_auto     := v_total_auto + v_earned;
    v_total_possible := v_total_possible + v_answer.points;
  END LOOP;

  UPDATE quiz_attempts SET
    score          = v_total_auto,
    max_score      = v_total_possible,
    percentage     = CASE WHEN v_total_possible > 0
                          THEN ROUND((v_total_auto / v_total_possible) * 100, 2)
                          ELSE 0 END,
    grading_status = CASE WHEN v_has_manual THEN 'pending_manual' ELSE 'auto_graded' END,
    status         = CASE WHEN v_has_manual THEN 'grading' ELSE 'graded' END,
    passed         = CASE WHEN v_has_manual THEN NULL
                          ELSE (ROUND((v_total_auto / NULLIF(v_total_possible, 0)) * 100, 2)) >=
                               (SELECT passing_score FROM quizzes WHERE id = v_quiz_id) END,
    updated_at     = NOW()
  WHERE id = p_attempt_id;
END;
$$ LANGUAGE plpgsql;

CREATE OR REPLACE FUNCTION fn_refresh_mv_course_summary()
RETURNS VOID AS $$
BEGIN
  REFRESH MATERIALIZED VIEW CONCURRENTLY mv_course_summary;
END;
$$ LANGUAGE plpgsql;

-- =============================================================================
-- SECTION 36: MATERIALIZED VIEWS & REGULAR VIEWS
-- =============================================================================

CREATE MATERIALIZED VIEW mv_course_summary AS
SELECT
  c.id, c.title, c.slug, c.short_description, c.thumbnail_url,
  c.level, c.language, c.tags, c.required_packages, c.is_free,
  c.is_featured, c.is_bestseller, c.status, c.is_published, c.published_at,
  c.total_students, c.total_topics, c.total_duration_minutes,
  c.rating_avg, c.rating_count, c.completion_rate,
  cat.name     AS category_name,
  cat.slug     AS category_slug,
  u.name       AS instructor_name,
  u.avatar_url AS instructor_avatar_url
FROM courses c
JOIN categories cat ON cat.id = c.category_id
JOIN users u        ON u.id   = c.instructor_id
WHERE c.is_published = TRUE AND c.deleted_at IS NULL;

CREATE UNIQUE INDEX ON mv_course_summary(id);
CREATE INDEX ON mv_course_summary(category_slug);
CREATE INDEX ON mv_course_summary(rating_avg DESC);
CREATE INDEX ON mv_course_summary(total_students DESC);

CREATE VIEW v_student_overview AS
SELECT
  u.id AS user_id, u.name, u.email, u.level, u.xp,
  u.streak_days, u.longest_streak_days,
  COUNT(DISTINCT e.id)                                                AS total_enrollments,
  COUNT(DISTINCT e.id) FILTER (WHERE e.completed_at IS NOT NULL)      AS total_completions,
  COUNT(DISTINCT cert.id)                                              AS total_certificates,
  COALESCE(SUM(ws.watched_seconds) / 60.0, 0)                         AS total_watch_minutes,
  COUNT(DISTINCT qa.id)                                                AS total_quiz_attempts,
  COALESCE(AVG(qa.percentage) FILTER (WHERE qa.status = 'graded'), 0) AS avg_quiz_score
FROM users u
LEFT JOIN enrollments e     ON e.user_id    = u.id AND e.is_active = TRUE
LEFT JOIN certificates cert ON cert.user_id = u.id
LEFT JOIN watch_sessions ws ON ws.user_id   = u.id
LEFT JOIN quiz_attempts qa  ON qa.user_id   = u.id
WHERE u.deleted_at IS NULL AND u.role = 'student'
GROUP BY u.id, u.name, u.email, u.level, u.xp, u.streak_days, u.longest_streak_days;

-- =============================================================================
-- SECTION 37: FULL-TEXT SEARCH INDEXES
-- =============================================================================

CREATE INDEX idx_courses_fts ON courses USING GIN (
  to_tsvector('indonesian',
    COALESCE(title,'') || ' ' || COALESCE(short_description,'') || ' ' || COALESCE(description,''))
);

CREATE INDEX idx_users_fts ON users USING GIN (
  to_tsvector('simple', COALESCE(name,'') || ' ' || COALESCE(email,''))
);

-- =============================================================================
-- SECTION 38: ROW LEVEL SECURITY (RLS) POLICIES
-- =============================================================================

ALTER TABLE users                  ENABLE ROW LEVEL SECURITY;
ALTER TABLE enrollments            ENABLE ROW LEVEL SECURITY;
ALTER TABLE topic_progress         ENABLE ROW LEVEL SECURITY;
ALTER TABLE quiz_attempts          ENABLE ROW LEVEL SECURITY;
ALTER TABLE answers                ENABLE ROW LEVEL SECURITY;
ALTER TABLE assignment_submissions ENABLE ROW LEVEL SECURITY;
ALTER TABLE notifications          ENABLE ROW LEVEL SECURITY;
ALTER TABLE bookmarks              ENABLE ROW LEVEL SECURITY;
ALTER TABLE likes                  ENABLE ROW LEVEL SECURITY;

CREATE POLICY policy_users_self ON users
  USING (
    id = NULLIF(current_setting('app.user_id', TRUE), '')
    OR NULLIF(current_setting('app.user_role', TRUE), '') IN ('super_admin', 'admin', 'instructor', 'moderator')
  );

CREATE POLICY policy_enrollments_read ON enrollments
  FOR SELECT USING (
    user_id = NULLIF(current_setting('app.user_id', TRUE), '')
    OR NULLIF(current_setting('app.user_role', TRUE), '') IN ('super_admin', 'admin', 'instructor')
  );

CREATE POLICY policy_topic_progress_own ON topic_progress
  FOR ALL
  USING    (user_id = NULLIF(current_setting('app.user_id', TRUE), ''))
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', TRUE), ''));

CREATE POLICY policy_quiz_attempts_read ON quiz_attempts
  FOR SELECT USING (
    user_id = NULLIF(current_setting('app.user_id', TRUE), '')
    OR NULLIF(current_setting('app.user_role', TRUE), '') IN ('super_admin', 'admin', 'instructor')
  );

CREATE POLICY policy_answers_read ON answers
  FOR SELECT USING (
    EXISTS (
      SELECT 1 FROM quiz_attempts qa
      WHERE qa.id = answers.attempt_id
        AND (
          qa.user_id = NULLIF(current_setting('app.user_id', TRUE), '')
          OR NULLIF(current_setting('app.user_role', TRUE), '') IN ('super_admin', 'admin', 'instructor')
        )
    )
  );

CREATE POLICY policy_submissions_read ON assignment_submissions
  FOR SELECT USING (
    user_id = NULLIF(current_setting('app.user_id', TRUE), '')
    OR NULLIF(current_setting('app.user_role', TRUE), '') IN ('super_admin', 'admin', 'instructor')
  );

CREATE POLICY policy_notifications_own ON notifications
  FOR ALL
  USING    (user_id = NULLIF(current_setting('app.user_id', TRUE), ''))
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', TRUE), ''));

CREATE POLICY policy_bookmarks_own ON bookmarks
  FOR ALL
  USING    (user_id = NULLIF(current_setting('app.user_id', TRUE), ''))
  WITH CHECK (user_id = NULLIF(current_setting('app.user_id', TRUE), ''));

CREATE POLICY policy_likes_write ON likes
  FOR INSERT WITH CHECK (user_id = NULLIF(current_setting('app.user_id', TRUE), ''));

CREATE POLICY policy_likes_delete ON likes
  FOR DELETE USING (user_id = NULLIF(current_setting('app.user_id', TRUE), ''));

CREATE POLICY policy_likes_read ON likes
  FOR SELECT USING (TRUE);

-- =============================================================================
-- SECTION 39: FINAL CONSTRAINTS & VALIDATION
-- =============================================================================

CREATE UNIQUE INDEX idx_subjects_unique_order  ON subjects(course_id, sort_order);
CREATE UNIQUE INDEX idx_topics_unique_order    ON topics(subject_id, sort_order);
CREATE UNIQUE INDEX idx_materials_unique_order ON materials(topic_id, sort_order);
CREATE UNIQUE INDEX idx_questions_unique_order ON questions(quiz_id, sort_order);

CREATE UNIQUE INDEX idx_subscriptions_active_per_user ON subscriptions(user_id)
  WHERE status = 'active';

ALTER TABLE certificates
  ADD CONSTRAINT chk_cert_number_format
  CHECK (certificate_number = UPPER(certificate_number));

-- =============================================================================
-- SECTION 40: TABLE DOCUMENTATION
-- =============================================================================

COMMENT ON TABLE users                  IS 'Core user accounts. Supports multi-role: super_admin, admin, instructor, moderator, student';
COMMENT ON TABLE packages               IS 'Subscription tiers: free, basic, pro, enterprise';
COMMENT ON TABLE subscriptions          IS 'User subscription records with billing lifecycle management';
COMMENT ON TABLE invoices               IS 'Payment invoices tied to subscriptions';
COMMENT ON TABLE coupons                IS 'Discount coupon definitions and usage tracking';
COMMENT ON TABLE coupon_usages          IS 'Coupon redemption log. subscription_id FK added in v1.1.0';
COMMENT ON TABLE courses                IS 'Top-level course entity. Contains denormalized stats updated via triggers';
COMMENT ON TABLE subjects               IS 'Course chapters/modules. Ordered within a course';
COMMENT ON TABLE topics                 IS 'Lesson units within a subject. Contains materials, quizzes, assignments';
COMMENT ON TABLE materials              IS 'Content items within a topic: video, article, pdf, image, audio, link';
COMMENT ON TABLE videos                 IS 'Video metadata including multi-quality HLS URLs and processing status';
COMMENT ON TABLE enrollments            IS 'Student-course relationship with progress tracking';
COMMENT ON TABLE topic_progress         IS 'Per-topic completion state per student per enrollment';
COMMENT ON TABLE watch_sessions         IS 'Granular video watch tracking. PK is (id, started_at) — partition key included';
COMMENT ON TABLE quizzes                IS 'Quiz configuration attached to a topic';
COMMENT ON TABLE questions              IS 'Supports 8 question types: MC, multi_select, true_false, short_answer, essay, fill_blank, matching, ordering';
COMMENT ON TABLE quiz_attempts          IS 'Each quiz attempt by a student with scoring';
COMMENT ON TABLE answers                IS 'Per-question answer within an attempt with auto/manual grading';
COMMENT ON TABLE assignments            IS 'Assignment definitions with rubric and submission rules';
COMMENT ON TABLE assignment_submissions IS 'Student submissions. ID prefix changed to asub in v1.1.0';
COMMENT ON TABLE certificates           IS 'Issued completion certificates with verification URL';
COMMENT ON TABLE comments               IS 'Threaded discussion comments on topics, supports timestamp anchoring';
COMMENT ON TABLE likes                  IS 'Unified like/reaction on multiple resource types';
COMMENT ON TABLE bookmarks              IS 'User bookmarks on various resources with optional notes';
COMMENT ON TABLE reviews                IS 'Course reviews and ratings by enrolled students';
COMMENT ON TABLE notifications          IS 'In-app notifications per user. PK is (id, created_at) — partition key included';
COMMENT ON TABLE audit_log              IS 'Immutable audit trail. PK is (id, timestamp) — partition key included; uses sequence instead of BIGSERIAL';
COMMENT ON TABLE webhooks               IS 'Outbound webhook subscriptions for integration with external systems';
COMMENT ON TABLE webhook_deliveries     IS 'Webhook delivery log. PK is (id, triggered_at) — partition key included';
COMMENT ON TABLE xp_history             IS 'XP earn history per user. PK is (id, earned_at) — partition key included';
COMMENT ON TABLE badges                 IS 'Achievement badge definitions with award criteria';
COMMENT ON TABLE user_badges            IS 'Badges earned by each user';
COMMENT ON TABLE leaderboard_snapshots  IS 'Periodic leaderboard snapshots (refreshed by background job)';
COMMENT ON TABLE reports                IS 'User-submitted content reports for moderation';
COMMENT ON TABLE system_settings        IS 'Key-value platform configuration. updated_at trigger added in v1.1.0 (BUG 12 fix)';
COMMENT ON TABLE feature_flags          IS 'Feature flag definitions with rollout and package controls';
COMMENT ON TABLE user_activity_log      IS 'User activity log. PK is (id, created_at); sequence created separately (v1.1.0 fix BUG 1+2)';

-- =============================================================================
-- END OF SCHEMA v1.1.1
-- =============================================================================