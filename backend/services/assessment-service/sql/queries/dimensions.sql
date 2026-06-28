-- name: InsertAssessmentDimension :exec
INSERT INTO assessment_dimensions (assessment_id, dimension) VALUES ($1, $2);

-- name: ListDimensionsByAssessment :many
SELECT dimension FROM assessment_dimensions WHERE assessment_id = $1;

-- name: BatchListDimensionsByAssessments :many
SELECT assessment_id, dimension FROM assessment_dimensions
WHERE assessment_id = ANY($1::uuid[]);
