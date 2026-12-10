-- name: ListBanks :many
SELECT id, name FROM banks ORDER BY name, id;
-- name: CreateBank :one
INSERT INTO banks (id, name) VALUES ($1, $2) RETURNING id, name;
-- name: UpdateBank :one
UPDATE banks SET name = $2 WHERE id = $1 RETURNING id, name;
-- name: DeleteBank :execrows
DELETE FROM banks WHERE id = $1;
