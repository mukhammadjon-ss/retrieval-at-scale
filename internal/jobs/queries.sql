-- internal/jobs/queries.sql
-- name: GetJob :one
SELECT * FROM jobs WHERE id = $1;