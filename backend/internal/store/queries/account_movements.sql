-- name: ListAccountMovements :many
SELECT am.id, am.account_id, am.amount::text AS amount, am.occurred_at::text AS occurred_at, am.movement_type_id, mt.name AS movement_type_name, am.service_id, s.name AS service_name, am.description, am.credit_card_id, cc.name AS credit_card_name, am.created_by, (u.name || ' ' || u.lastname)::text AS created_by_name
FROM account_movements am LEFT JOIN movement_types mt ON mt.id=am.movement_type_id LEFT JOIN services s ON s.id=am.service_id LEFT JOIN credit_cards cc ON cc.id=am.credit_card_id JOIN users u ON u.id=am.created_by
WHERE am.account_id=$1 AND am.occurred_at >= $2 AND am.occurred_at < $3 ORDER BY am.occurred_at, am.id;
-- name: GetAccountMovement :one
SELECT am.id, am.account_id, am.amount::text AS amount, am.occurred_at::text AS occurred_at, am.movement_type_id, mt.name AS movement_type_name, am.service_id, s.name AS service_name, am.description, am.credit_card_id, cc.name AS credit_card_name, am.created_by, (u.name || ' ' || u.lastname)::text AS created_by_name
FROM account_movements am LEFT JOIN movement_types mt ON mt.id=am.movement_type_id LEFT JOIN services s ON s.id=am.service_id LEFT JOIN credit_cards cc ON cc.id=am.credit_card_id JOIN users u ON u.id=am.created_by WHERE am.id=$1;
-- name: AccountBalance :one
SELECT round(COALESCE(SUM(amount),0),2)::text FROM account_movements WHERE account_id=$1;
-- name: GetAccountType :one
SELECT account_type FROM accounts WHERE id=$1;
-- name: GetAccountMovementForUpdate :one
SELECT account_id, created_by FROM account_movements WHERE id=$1 FOR UPDATE;
-- name: CreateAccountMovement :exec
INSERT INTO account_movements (id,account_id,amount,occurred_at,movement_type_id,service_id,description,credit_card_id,created_by) VALUES (sqlc.arg(id),sqlc.arg(account_id),sqlc.arg(amount)::text::numeric,sqlc.arg(occurred_at)::date,sqlc.narg(movement_type_id),sqlc.narg(service_id),sqlc.narg(description),sqlc.narg(credit_card_id),sqlc.arg(created_by));
-- name: UpdateAccountMovement :exec
UPDATE account_movements SET amount=sqlc.arg(amount)::text::numeric,occurred_at=sqlc.arg(occurred_at)::date,movement_type_id=sqlc.narg(movement_type_id),service_id=sqlc.narg(service_id),description=sqlc.narg(description),credit_card_id=sqlc.narg(credit_card_id) WHERE id=sqlc.arg(id);
-- name: DeleteAccountMovement :execrows
DELETE FROM account_movements WHERE id=$1;
-- name: GetCreditCardPaymentTypeID :one
SELECT id FROM movement_types WHERE applies_to='credit_card' AND is_credit_card_payment;
-- name: InsertLinkedCreditCardMovement :exec
INSERT INTO credit_card_movements (id,credit_card_id,amount,occurred_at,movement_type_id,description,created_by,account_movement_id) VALUES (sqlc.arg(id),sqlc.arg(credit_card_id),-(sqlc.arg(amount)::text::numeric),sqlc.arg(occurred_at)::date,sqlc.arg(movement_type_id),sqlc.narg(description),sqlc.arg(created_by),sqlc.arg(account_movement_id));
-- name: UpdateLinkedCreditCardMovement :execrows
UPDATE credit_card_movements SET credit_card_id=sqlc.arg(credit_card_id),amount=-(sqlc.arg(amount)::text::numeric),occurred_at=sqlc.arg(occurred_at)::date,description=sqlc.narg(description) WHERE account_movement_id=sqlc.arg(account_movement_id);
-- name: DeleteLinkedCreditCardMovement :exec
DELETE FROM credit_card_movements WHERE account_movement_id=$1;
