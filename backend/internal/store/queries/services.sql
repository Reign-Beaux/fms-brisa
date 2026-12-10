-- name: ListServices :many
SELECT id, name FROM services ORDER BY name, id;
-- name: CreateService :one
INSERT INTO services (id, name) VALUES ($1, $2) RETURNING id, name;
-- name: UpdateService :one
UPDATE services SET name = $2 WHERE id = $1 RETURNING id, name;
-- name: DeleteService :execrows
DELETE FROM services WHERE id = $1;
