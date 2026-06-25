CREATE TABLE candidates (
    id         UUID        PRIMARY KEY,
    full_name  TEXT        NOT NULL,
    email      TEXT        NOT NULL UNIQUE,
    bio        TEXT        NOT NULL DEFAULT '',
    location   TEXT        NOT NULL DEFAULT '',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE capability_scores (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    candidate_id      UUID        NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
    dimension         TEXT        NOT NULL,
    score             INTEGER     NOT NULL CHECK (score BETWEEN 0 AND 100),
    confidence        TEXT        NOT NULL DEFAULT 'CAPABILITY_CONFIDENCE_LOW',
    evidence_count    INTEGER     NOT NULL DEFAULT 0,
    last_evaluated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (candidate_id, dimension)
);

CREATE TABLE submission_summaries (
    id               UUID        PRIMARY KEY,
    candidate_id     UUID        NOT NULL REFERENCES candidates(id) ON DELETE CASCADE,
    assessment_id    TEXT        NOT NULL,
    assessment_title TEXT        NOT NULL,
    overall_score    INTEGER     NOT NULL DEFAULT 0,
    submitted_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX ON capability_scores (candidate_id);
CREATE INDEX ON submission_summaries (candidate_id, submitted_at DESC);
