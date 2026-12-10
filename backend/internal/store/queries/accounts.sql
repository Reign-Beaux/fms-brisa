-- name: ListAccounts :many
SELECT a.id, a.account_type, a.user_id, COALESCE(u.name || ' ' || u.lastname, '')::text AS user_name, a.bank_id, b.name AS bank_name, a.account_number, balance.balance::text AS balance
FROM accounts a LEFT JOIN users u ON u.id=a.user_id LEFT JOIN banks b ON b.id=a.bank_id
LEFT JOIN LATERAL (SELECT round(COALESCE(SUM(amount),0),2)::text AS balance FROM account_movements WHERE account_id=a.id) balance ON true
ORDER BY (a.account_type='cash') DESC, user_name, bank_name, a.account_number, a.id;
-- name: GetAccount :one
SELECT a.id, a.account_type, a.user_id, COALESCE(u.name || ' ' || u.lastname, '')::text AS user_name, a.bank_id, b.name AS bank_name, a.account_number, balance.balance::text AS balance
FROM accounts a LEFT JOIN users u ON u.id=a.user_id LEFT JOIN banks b ON b.id=a.bank_id
LEFT JOIN LATERAL (SELECT round(COALESCE(SUM(amount),0),2)::text AS balance FROM account_movements WHERE account_id=a.id) balance ON true WHERE a.id=$1;
-- name: CreateAccount :exec
INSERT INTO accounts (id, account_type, user_id, bank_id, account_number) VALUES ($1, 'bank', $2, $3, $4);
-- name: UpdateAccount :execrows
UPDATE accounts SET bank_id=$2, account_number=$3 WHERE id=$1 AND account_type='bank';
-- name: DeleteAccount :execrows
DELETE FROM accounts WHERE id=$1 AND account_type='bank';
