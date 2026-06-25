CREATE TABLE IF NOT EXISTS submission_scores (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id UUID        NOT NULL UNIQUE,
    candidate_id  UUID        NOT NULL,
    overall_score INT         NOT NULL DEFAULT 0,
    status        TEXT        NOT NULL,
    llm_provider  TEXT        NOT NULL,
    llm_model     TEXT        NOT NULL,
    evaluated_at  TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS dimension_scores (
    id        UUID             PRIMARY KEY DEFAULT gen_random_uuid(),
    score_id  UUID             NOT NULL REFERENCES submission_scores(id) ON DELETE CASCADE,
    dimension TEXT             NOT NULL,
    score     INT              NOT NULL,
    weight    DOUBLE PRECISION NOT NULL,
    reasoning TEXT             NOT NULL
);

CREATE INDEX IF NOT EXISTS dimension_scores_score_id_idx ON dimension_scores(score_id);
