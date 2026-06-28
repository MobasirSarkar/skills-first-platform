-- name: InsertDimensionScore :exec
INSERT INTO dimension_scores (score_id, dimension, score, weight, reasoning)
VALUES ($1, $2, $3, $4, $5);

-- name: DeleteDimensionScoresByScoreID :exec
DELETE FROM dimension_scores WHERE score_id = $1;

-- name: ListDimensionScoresByScoreID :many
SELECT * FROM dimension_scores WHERE score_id = $1;

-- name: BatchListDimensionScoresByScoreIDs :many
SELECT * FROM dimension_scores WHERE score_id = ANY($1::uuid[]);
