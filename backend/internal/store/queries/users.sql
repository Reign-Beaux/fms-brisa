-- name: ListUsers :many
SELECT id, name, lastname FROM users ORDER BY name, lastname, id;
-- name: GetUser :one
SELECT id, name, lastname FROM users WHERE id = $1;
-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE id = $1);
