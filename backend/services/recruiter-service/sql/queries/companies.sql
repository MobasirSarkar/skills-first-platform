-- name: CreateCompany :one
INSERT INTO companies (recruiter_user_id, name, website, description)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetCompany :one
SELECT * FROM companies WHERE id = $1;

-- name: CompanyExists :one
SELECT EXISTS(SELECT 1 FROM companies WHERE id = $1);

-- name: UpdateCompany :one
UPDATE companies SET name = $1, website = $2, description = $3
WHERE id = $4
RETURNING *;
