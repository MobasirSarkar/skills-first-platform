CREATE TABLE IF NOT EXISTS companies (
    id                UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    recruiter_user_id UUID        NOT NULL,
    name              TEXT        NOT NULL,
    website           TEXT        NOT NULL DEFAULT '',
    description       TEXT        NOT NULL DEFAULT '',
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS jobs (
    id          UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    company_id  UUID        NOT NULL REFERENCES companies(id) ON DELETE CASCADE,
    title       TEXT        NOT NULL,
    description TEXT        NOT NULL,
    status      TEXT        NOT NULL DEFAULT 'JOB_STATUS_DRAFT',
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS job_requirements (
    id        UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id    UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    dimension TEXT NOT NULL,
    min_score INT  NOT NULL,
    required  BOOL NOT NULL
);

CREATE TABLE IF NOT EXISTS shortlists (
    id           UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id       UUID        NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    candidate_id UUID        NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE(job_id, candidate_id)
);

CREATE INDEX IF NOT EXISTS jobs_company_id_idx ON jobs(company_id);
CREATE INDEX IF NOT EXISTS job_requirements_job_id_idx ON job_requirements(job_id);
CREATE INDEX IF NOT EXISTS shortlists_job_id_idx ON shortlists(job_id);
CREATE INDEX IF NOT EXISTS shortlists_candidate_id_idx ON shortlists(candidate_id);
