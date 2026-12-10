-- name: ListCreditCardMovements :many
SELECT m.id,m.credit_card_id,m.amount::text AS amount,m.occurred_at::text AS occurred_at,m.movement_type_id,mt.name AS movement_type_name,m.service_id,s.name AS service_name,m.description,m.created_by,(u.name || ' ' || u.lastname)::text AS created_by_name,m.account_movement_id
FROM credit_card_movements m JOIN movement_types mt ON mt.id=m.movement_type_id LEFT JOIN services s ON s.id=m.service_id JOIN users u ON u.id=m.created_by
WHERE m.credit_card_id=$1 AND m.occurred_at >= $2 AND m.occurred_at < $3 ORDER BY m.occurred_at,m.id;
-- name: GetCreditCardMovement :one
SELECT m.id,m.credit_card_id,m.amount::text AS amount,m.occurred_at::text AS occurred_at,m.movement_type_id,mt.name AS movement_type_name,m.service_id,s.name AS service_name,m.description,m.created_by,(u.name || ' ' || u.lastname)::text AS created_by_name,m.account_movement_id
FROM credit_card_movements m JOIN movement_types mt ON mt.id=m.movement_type_id LEFT JOIN services s ON s.id=m.service_id JOIN users u ON u.id=m.created_by WHERE m.id=$1;
-- name: CreditCardMovementTotals :one
SELECT round(COALESCE(SUM(-amount) FILTER (WHERE amount<0),0),2)::text AS charges, round(COALESCE(SUM(amount) FILTER (WHERE amount>0),0),2)::text AS payments FROM credit_card_movements WHERE credit_card_id=$1 AND occurred_at >= $2 AND occurred_at < $3;
-- name: GetCreditCardMovementForUpdate :one
SELECT account_movement_id FROM credit_card_movements WHERE id=$1 FOR UPDATE;
-- name: GetCreditCardMovementLink :one
SELECT account_movement_id FROM credit_card_movements WHERE id=$1;
-- name: CreateCreditCardMovement :exec
INSERT INTO credit_card_movements (id,credit_card_id,amount,occurred_at,movement_type_id,service_id,description,created_by,account_movement_id) VALUES (sqlc.arg(id),sqlc.arg(credit_card_id),sqlc.arg(amount)::text::numeric,sqlc.arg(occurred_at)::date,sqlc.arg(movement_type_id),sqlc.narg(service_id),sqlc.narg(description),sqlc.arg(created_by),NULL);
-- name: UpdateCreditCardMovement :exec
UPDATE credit_card_movements SET amount=sqlc.arg(amount)::text::numeric,occurred_at=sqlc.arg(occurred_at)::date,movement_type_id=sqlc.arg(movement_type_id),service_id=sqlc.narg(service_id),description=sqlc.narg(description) WHERE id=sqlc.arg(id);
-- name: DeleteCreditCardMovement :execrows
DELETE FROM credit_card_movements WHERE id=$1 AND account_movement_id IS NULL;
