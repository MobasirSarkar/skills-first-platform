CREATE TABLE IF NOT EXISTS assessments (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    title            TEXT        NOT NULL,
    description      TEXT        NOT NULL,
    difficulty       INT         NOT NULL,
    duration_minutes INT         NOT NULL,
    category         TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS assessment_dimensions (
    assessment_id UUID NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
    dimension     TEXT NOT NULL,
    PRIMARY KEY (assessment_id, dimension)
);

CREATE TABLE IF NOT EXISTS tasks (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id   UUID NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
    description     TEXT NOT NULL,
    "order"         INT  NOT NULL,
    submission_type TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS resources (
    id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id UUID NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
    name          TEXT NOT NULL,
    type          TEXT NOT NULL,
    content       TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS submissions (
    id            UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    assessment_id UUID        NOT NULL REFERENCES assessments(id) ON DELETE CASCADE,
    candidate_id  UUID        NOT NULL,
    status        TEXT        NOT NULL,
    started_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    submitted_at  TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS task_submissions (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    submission_id   UUID NOT NULL REFERENCES submissions(id) ON DELETE CASCADE,
    task_id         UUID NOT NULL REFERENCES tasks(id) ON DELETE CASCADE,
    content         TEXT NOT NULL,
    submission_type TEXT NOT NULL,
    UNIQUE (submission_id, task_id)
);

CREATE INDEX IF NOT EXISTS assessment_dimensions_assessment_id_idx ON assessment_dimensions(assessment_id);
CREATE INDEX IF NOT EXISTS tasks_assessment_id_idx ON tasks(assessment_id);
CREATE INDEX IF NOT EXISTS resources_assessment_id_idx ON resources(assessment_id);
CREATE INDEX IF NOT EXISTS submissions_assessment_id_idx ON submissions(assessment_id);
CREATE INDEX IF NOT EXISTS submissions_candidate_id_idx ON submissions(candidate_id);
CREATE INDEX IF NOT EXISTS task_submissions_submission_id_idx ON task_submissions(submission_id);
