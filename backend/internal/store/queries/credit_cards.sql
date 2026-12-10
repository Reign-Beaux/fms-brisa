-- name: ListCreditCards :many
SELECT c.id, c.user_id, (u.name || ' ' || u.lastname)::text AS user_name, c.bank_id, b.name AS bank_name, c.name FROM credit_cards c JOIN users u ON u.id=c.user_id JOIN banks b ON b.id=c.bank_id ORDER BY user_name, c.name, c.id;
-- name: GetCreditCard :one
SELECT c.id, c.user_id, (u.name || ' ' || u.lastname)::text AS user_name, c.bank_id, b.name AS bank_name, c.name FROM credit_cards c JOIN users u ON u.id=c.user_id JOIN banks b ON b.id=c.bank_id WHERE c.id=$1;
-- name: CreateCreditCard :exec
INSERT INTO credit_cards (id,user_id,bank_id,name) VALUES ($1,$2,$3,$4);
-- name: UpdateCreditCard :execrows
UPDATE credit_cards SET bank_id=$2,name=$3 WHERE id=$1;
-- name: DeleteCreditCard :execrows
DELETE FROM credit_cards WHERE id=$1;
