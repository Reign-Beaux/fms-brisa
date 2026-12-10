-- name: CreateBalanceCheck :one
WITH created AS (
 INSERT INTO balance_checks (id, account_id, amount, created_by) VALUES ($1, $2, $3, $4)
 RETURNING id, account_id, amount, checked_at, created_by
)
SELECT c.id, c.account_id, c.amount::text AS amount, c.checked_at, c.created_by, (u.name || ' ' || u.lastname)::text AS created_by_name
FROM created c JOIN users u ON u.id=c.created_by;

-- name: ListReconciliation :many
SELECT a.id, a.account_type, b.name AS bank_name, a.account_number,
 u.name AS user_first_name, u.lastname AS user_last_name,
 balance.amount::text AS calculated_balance,
 COALESCE(last_check.amount::text, '')::text AS real_balance, last_check.checked_at, COALESCE(last_check.checked_by_name, '')::text AS checked_by_name,
 COALESCE(round(last_check.amount - balance.amount, 2)::text, '')::text AS difference
FROM accounts a
LEFT JOIN banks b ON b.id=a.bank_id
LEFT JOIN users u ON u.id=a.user_id
CROSS JOIN LATERAL (SELECT round(COALESCE(SUM(amount),0),2) AS amount FROM account_movements WHERE account_id=a.id) balance
LEFT JOIN LATERAL (
 SELECT bc.amount, bc.checked_at, (cu.name || ' ' || cu.lastname)::text AS checked_by_name
 FROM balance_checks bc JOIN users cu ON cu.id=bc.created_by WHERE bc.account_id=a.id
 ORDER BY bc.checked_at DESC, bc.id DESC LIMIT 1
) last_check ON true
ORDER BY (a.account_type='cash') DESC, (u.name || ' ' || u.lastname), b.name, a.account_number, a.id;

-- name: ReconciliationTotals :one
SELECT round(COALESCE(SUM(balance.amount),0),2)::text AS calculated_total,
 round(COALESCE(SUM(last_check.amount),0),2)::text AS real_total,
 round(COALESCE(SUM(last_check.amount),0)-COALESCE(SUM(balance.amount),0),2)::text AS difference_total
FROM accounts a
CROSS JOIN LATERAL (SELECT COALESCE(SUM(amount),0) AS amount FROM account_movements WHERE account_id=a.id) balance
LEFT JOIN LATERAL (SELECT amount FROM balance_checks WHERE account_id=a.id ORDER BY checked_at DESC, id DESC LIMIT 1) last_check ON true;
