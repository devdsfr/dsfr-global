package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

// schema holds idempotent DDL applied at startup. Neon (unlike a local Docker
// Postgres) has no init hooks, so the API ensures its schema exists on boot.
const schema = `
CREATE EXTENSION IF NOT EXISTS "pgcrypto";

CREATE TABLE IF NOT EXISTS users (
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name           VARCHAR(120) NOT NULL,
    email          VARCHAR(255) NOT NULL UNIQUE,
    password_hash  VARCHAR(255) NOT NULL,
    country        VARCHAR(80),
    language       VARCHAR(40),
    role           VARCHAR(80),
    target_role    VARCHAR(80),
    target_country VARCHAR(80),
    english_level  VARCHAR(2) CHECK (english_level IN ('A1','A2','B1','B2','C1','C2')),
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_users_email ON users (email);

-- Opaque auth tokens (refresh + password reset), replacing the former Redis store.
CREATE TABLE IF NOT EXISTS auth_tokens (
    token       TEXT PRIMARY KEY,
    user_id     TEXT NOT NULL,
    kind        TEXT NOT NULL CHECK (kind IN ('refresh','reset')),
    expires_at  TIMESTAMPTZ NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_auth_tokens_expires ON auth_tokens (expires_at);

-- Career assets: résumé and target job (one active of each per user for now).
CREATE TABLE IF NOT EXISTS resumes (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    headline   VARCHAR(160) NOT NULL DEFAULT '',
    raw_text   TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS jobs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL UNIQUE REFERENCES users(id) ON DELETE CASCADE,
    title      VARCHAR(160) NOT NULL,
    seniority  VARCHAR(80)  NOT NULL DEFAULT '',
    stack      VARCHAR(255) NOT NULL DEFAULT '',
    raw_text   TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- AI-generated interview scripts (teleprompter practice sessions).
CREATE TABLE IF NOT EXISTS interviews (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    level      VARCHAR(20) NOT NULL DEFAULT 'beginner',
    turns      JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_interviews_user_created ON interviews (user_id, created_at DESC);

-- Jobs started as one-per-user; users now track several openings at once,
-- so the UNIQUE(user_id) constraint is dropped and one job is flagged active.
ALTER TABLE jobs DROP CONSTRAINT IF EXISTS jobs_user_id_key;
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS is_active BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS company VARCHAR(160) NOT NULL DEFAULT '';
CREATE INDEX IF NOT EXISTS idx_jobs_user ON jobs (user_id, created_at DESC);

-- Interviews are generated for a specific job.
ALTER TABLE interviews ADD COLUMN IF NOT EXISTS job_id UUID REFERENCES jobs(id) ON DELETE SET NULL;

-- AI evaluation of each spoken answer (from the browser's speech transcript).
CREATE TABLE IF NOT EXISTS answer_evaluations (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    interview_id UUID REFERENCES interviews(id) ON DELETE CASCADE,
    turn_index   INT NOT NULL,
    transcript   TEXT NOT NULL,
    score        INT NOT NULL,
    fluency      INT NOT NULL DEFAULT 0,
    grammar      INT NOT NULL DEFAULT 0,
    vocabulary   INT NOT NULL DEFAULT 0,
    tips         JSONB NOT NULL DEFAULT '[]'::jsonb,
    improved     TEXT NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_evals_user_created ON answer_evaluations (user_id, created_at DESC);

-- Technical practice: answers are graded on content against the turn's expected
-- points, not only on language. topic is denormalised onto the evaluation so the
-- per-topic breakdown survives the interview script being regenerated.
ALTER TABLE answer_evaluations ADD COLUMN IF NOT EXISTS content INT NOT NULL DEFAULT 0;
ALTER TABLE answer_evaluations ADD COLUMN IF NOT EXISTS topic VARCHAR(40) NOT NULL DEFAULT '';
ALTER TABLE answer_evaluations ADD COLUMN IF NOT EXISTS covered JSONB NOT NULL DEFAULT '[]'::jsonb;
ALTER TABLE answer_evaluations ADD COLUMN IF NOT EXISTS missed JSONB NOT NULL DEFAULT '[]'::jsonb;

-- Partial index: rows without a topic are the pre-topic history and are never
-- part of the breakdown, so they stay out of the index.
CREATE INDEX IF NOT EXISTS idx_evals_user_topic
    ON answer_evaluations (user_id, topic) WHERE topic <> '';

-- Interview Prep Pack: an AI-generated study dossier for a specific job.
CREATE TABLE IF NOT EXISTS prep_packs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id     UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    content    JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_preppacks_user_job ON prep_packs (user_id, job_id, created_at DESC);

-- Post-interview debrief: the user recounts a REAL interview they just had and
-- the AI turns it into coaching. score feeds the DSFR Score alongside practice.
CREATE TABLE IF NOT EXISTS debriefs (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id     UUID REFERENCES jobs(id) ON DELETE SET NULL,
    notes      TEXT NOT NULL,
    score      INT NOT NULL DEFAULT 0,
    analysis   JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_debriefs_user_created ON debriefs (user_id, created_at DESC);

-- One row per finished practice session. Answer rows alone cannot answer
-- "how many times did I train today, and for which job", which is what the
-- activity calendar shows.
CREATE TABLE IF NOT EXISTS practice_sessions (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    interview_id UUID,
    job_id       UUID,
    job_title    VARCHAR(200) NOT NULL DEFAULT '',
    answers      INT NOT NULL DEFAULT 0,
    score        INT NOT NULL DEFAULT 0,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_sessions_user_created ON practice_sessions (user_id, created_at DESC);

-- Résumés tailored to a specific job, with the match score before and after.
CREATE TABLE IF NOT EXISTS resume_tailorings (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id         UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_title       VARCHAR(200) NOT NULL DEFAULT '',
    job_text        TEXT NOT NULL,
    original_resume TEXT NOT NULL,
    before_analysis JSONB NOT NULL,
    tailored_resume TEXT NOT NULL,
    after_analysis  JSONB NOT NULL,
    changes         JSONB NOT NULL DEFAULT '[]'::jsonb,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_tailorings_user_created ON resume_tailorings (user_id, created_at DESC);

-- Each job carries the résumé used for it. Empty = fall back to the base
-- résumé. Interviews, prep packs and debriefs for a job all read from here, so
-- switching job switches résumé.
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS resume_text TEXT NOT NULL DEFAULT '';
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS resume_score DOUBLE PRECISION NOT NULL DEFAULT 0;
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS resume_updated_at TIMESTAMPTZ;
ALTER TABLE resume_tailorings ADD COLUMN IF NOT EXISTS job_id UUID REFERENCES jobs(id) ON DELETE SET NULL;

-- GAP analysis: technical fit of the résumé against one job (AI). The
-- linguistic fit is computed from practice scores when the row is read.
CREATE TABLE IF NOT EXISTS gap_analyses (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    job_id     UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    content    JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_gap_user_job ON gap_analyses (user_id, job_id, created_at DESC);

-- DSFR Coach conversation history: the coach's memory across visits.
CREATE TABLE IF NOT EXISTS coach_messages (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role       VARCHAR(10) NOT NULL CHECK (role IN ('user','assistant')),
    content    TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_coach_user_created ON coach_messages (user_id, created_at DESC);

-- Progress report every 10 completed mock interviews. stats is computed from
-- the stored scores; corrections is the AI part, filled on demand.
CREATE TABLE IF NOT EXISTS progress_reports (
    id           UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id      UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    cycle        INT NOT NULL,
    period_start TIMESTAMPTZ NOT NULL,
    period_end   TIMESTAMPTZ NOT NULL,
    stats        JSONB NOT NULL,
    corrections  JSONB,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (user_id, cycle)
);

-- Source Job: the user's own JSearch (Google for Jobs) API key, encrypted.
CREATE TABLE IF NOT EXISTS job_source_settings (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    api_key_enc TEXT NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Where an imported job came from, so search results can show "Added".
ALTER TABLE jobs ADD COLUMN IF NOT EXISTS source_url TEXT NOT NULL DEFAULT '';

-- Speaking practice: Daily Practice (stand-ups replayed in English) and
-- Resume Talk (the spoken résumé). One table of items, one of attempts.
CREATE TABLE IF NOT EXISTS speech_settings (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    daily_teams JSONB NOT NULL DEFAULT '[]'::jsonb,
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS speech_items (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    module     VARCHAR(10) NOT NULL CHECK (module IN ('daily','resume')),
    kind       VARCHAR(20) NOT NULL,
    title      TEXT NOT NULL DEFAULT '',
    prompt     TEXT NOT NULL DEFAULT '',
    notes_pt   TEXT NOT NULL DEFAULT '',
    script     TEXT NOT NULL DEFAULT '',
    points     JSONB NOT NULL DEFAULT '[]'::jsonb,
    phrases    JSONB NOT NULL DEFAULT '[]'::jsonb,
    follow_ups JSONB NOT NULL DEFAULT '[]'::jsonb,
    day        DATE,
    team       TEXT NOT NULL DEFAULT '',
    job_id     UUID REFERENCES jobs(id) ON DELETE CASCADE,
    level      INT NOT NULL DEFAULT 1,
    best_score INT NOT NULL DEFAULT 0,
    attempts   INT NOT NULL DEFAULT 0,
    sort       INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS uq_speech_daily ON speech_items (user_id, day, team) WHERE module = 'daily';
CREATE INDEX IF NOT EXISTS idx_speech_items_user ON speech_items (user_id, module, day);

CREATE TABLE IF NOT EXISTS speech_attempts (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id          UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    item_id          UUID NOT NULL REFERENCES speech_items(id) ON DELETE CASCADE,
    support          INT NOT NULL DEFAULT 1,
    kind             VARCHAR(10) NOT NULL DEFAULT 'main',
    prompt           TEXT NOT NULL DEFAULT '',
    transcript       TEXT NOT NULL DEFAULT '',
    duration_ms      INT NOT NULL DEFAULT 0,
    long_pauses      INT NOT NULL DEFAULT 0,
    longest_pause_ms INT NOT NULL DEFAULT 0,
    words            INT NOT NULL DEFAULT 0,
    wpm              INT NOT NULL DEFAULT 0,
    fillers          INT NOT NULL DEFAULT 0,
    flow             INT NOT NULL DEFAULT 0,
    coverage         INT NOT NULL DEFAULT -1,
    grammar          INT NOT NULL DEFAULT 0,
    score            INT NOT NULL DEFAULT 0,
    xp               INT NOT NULL DEFAULT 0,
    covered          JSONB NOT NULL DEFAULT '[]'::jsonb,
    missed           JSONB NOT NULL DEFAULT '[]'::jsonb,
    tips             JSONB NOT NULL DEFAULT '[]'::jsonb,
    correction       JSONB,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_speech_attempts_item ON speech_attempts (item_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_speech_attempts_user ON speech_attempts (user_id, created_at DESC);

-- Progression engine: every spoken answer in any module (daily, interview,
-- resume) becomes a flow sample; module_progress holds each module's level.
CREATE TABLE IF NOT EXISTS flow_samples (
    id          UUID PRIMARY KEY,
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    module      VARCHAR(12) NOT NULL CHECK (module IN ('daily','interview','resume')),
    level       INT NOT NULL CHECK (level BETWEEN 1 AND 4),
    kind        VARCHAR(10) NOT NULL DEFAULT 'main',
    session_key VARCHAR(64) NOT NULL DEFAULT '',
    score       INT NOT NULL DEFAULT 0,
    flow        INT NOT NULL DEFAULT 0,
    duration_ms INT NOT NULL DEFAULT 0,
    long_pauses INT NOT NULL DEFAULT 0,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_flow_samples_level ON flow_samples (user_id, module, level, created_at DESC);

CREATE TABLE IF NOT EXISTS module_progress (
    user_id     UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    module      VARCHAR(12) NOT NULL,
    level       INT NOT NULL DEFAULT 1 CHECK (level BETWEEN 1 AND 4),
    unlocked    INT NOT NULL DEFAULT 1 CHECK (unlocked BETWEEN 1 AND 4),
    level_since TIMESTAMPTZ NOT NULL DEFAULT 'epoch',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, module)
);

-- One-time backfill of practice done before the engine existed, per user and
-- module (skipped once the user has any sample there). Old speaking support
-- 1/2/3 (script/keywords/free) maps to levels 1/3/4; past interview answers
-- were read from the teleprompter (level 1) and have no timing.
INSERT INTO flow_samples (id, user_id, module, level, kind, session_key, score, flow, duration_ms, long_pauses, created_at)
SELECT a.id, a.user_id, i.module, CASE a.support WHEN 2 THEN 3 WHEN 3 THEN 4 ELSE 1 END, a.kind, a.id::text,
       a.score, a.flow, a.duration_ms, a.long_pauses, a.created_at
FROM speech_attempts a JOIN speech_items i ON i.id = a.item_id
WHERE NOT EXISTS (SELECT 1 FROM flow_samples f WHERE f.user_id = a.user_id AND f.module = i.module)
ON CONFLICT (id) DO NOTHING;

INSERT INTO flow_samples (id, user_id, module, level, kind, session_key, score, flow, created_at)
SELECT e.id, e.user_id, 'interview', 1, 'main', COALESCE(e.interview_id::text, '') || ':' || to_char(e.created_at, 'YYYY-MM-DD'),
       e.score, e.fluency, e.created_at
FROM answer_evaluations e
WHERE NOT EXISTS (SELECT 1 FROM flow_samples f WHERE f.user_id = e.user_id AND f.module = 'interview')
ON CONFLICT (id) DO NOTHING;

-- Per-user AI provider configuration (BYOK). api_key_enc is AES-GCM encrypted.
CREATE TABLE IF NOT EXISTS ai_settings (
    user_id     UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
    provider    VARCHAR(20) NOT NULL CHECK (provider IN ('openai','anthropic','gemini')),
    api_key_enc TEXT NOT NULL,
    model       VARCHAR(80) NOT NULL DEFAULT '',
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
-- Groq added later: widen the provider check on existing databases.
ALTER TABLE ai_settings DROP CONSTRAINT IF EXISTS ai_settings_provider_check;
ALTER TABLE ai_settings ADD CONSTRAINT ai_settings_provider_check
    CHECK (provider IN ('openai','anthropic','gemini','groq','deepseek'));
`

// Migrate applies the schema. Safe to run on every startup.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	// Two API instances can boot at once (a deploy overlapping the old one).
	// Running the DDL concurrently deadlocks, so the instances take turns on a
	// transaction-scoped advisory lock; the second one finds everything in
	// place and its IF NOT EXISTS statements are no-ops.
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(7311284519)`); err != nil {
		return fmt.Errorf("migrate lock: %w", err)
	}
	if _, err := tx.Exec(ctx, schema); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
