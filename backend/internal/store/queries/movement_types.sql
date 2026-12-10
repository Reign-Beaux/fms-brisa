-- name: ListMovementTypes :many
SELECT id, name, applies_to, direction, is_credit_card_payment FROM movement_types WHERE (sqlc.narg(applies_to)::text IS NULL OR applies_to = sqlc.narg(applies_to)) ORDER BY name, id;
-- name: GetMovementType :one
SELECT id, name, applies_to, direction, is_credit_card_payment FROM movement_types WHERE id = $1;
-- name: CreateMovementType :one
INSERT INTO movement_types (id, name, applies_to, direction, is_credit_card_payment) VALUES ($1, $2, $3, $4, false) RETURNING id, name, applies_to, direction, is_credit_card_payment;
-- name: UpdateMovementType :one
UPDATE movement_types SET name = $2, applies_to = $3, direction = $4 WHERE id = $1 RETURNING id, name, applies_to, direction, is_credit_card_payment;
-- name: DeleteMovementType :execrows
DELETE FROM movement_types WHERE id = $1;
-- name: MovementTypeHasMovements :one
SELECT EXISTS(SELECT 1 FROM account_movements am WHERE am.movement_type_id = sqlc.arg(type_id)) OR EXISTS(SELECT 1 FROM credit_card_movements cm WHERE cm.movement_type_id = sqlc.arg(type_id));
