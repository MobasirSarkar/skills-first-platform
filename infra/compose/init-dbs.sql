-- Create one database per service (isolates data, mirrors production topology).
-- Runs once on first postgres container start.

CREATE DATABASE skills_identity;
CREATE DATABASE skills_candidate;
CREATE DATABASE skills_assessment;
CREATE DATABASE skills_scoring;
CREATE DATABASE skills_recruiter;
CREATE DATABASE skills_notification;
