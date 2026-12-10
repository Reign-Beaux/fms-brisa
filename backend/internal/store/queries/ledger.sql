-- name: ListLedgerMovements :many
SELECT am.id, am.account_id, a.account_type, b.name AS bank_name, a.account_number,
 au.name AS account_user_first_name, au.lastname AS account_user_last_name, am.amount::text AS amount,
 am.occurred_at::text AS occurred_at, mt.name AS movement_type_name, s.name AS service_name,
 am.description, cc.name AS credit_card_name, (u.name || ' ' || u.lastname)::text AS created_by_name
FROM account_movements am JOIN accounts a ON a.id=am.account_id
LEFT JOIN banks b ON b.id=a.bank_id LEFT JOIN users au ON au.id=a.user_id
LEFT JOIN movement_types mt ON mt.id=am.movement_type_id LEFT JOIN services s ON s.id=am.service_id
LEFT JOIN credit_cards cc ON cc.id=am.credit_card_id JOIN users u ON u.id=am.created_by
WHERE am.occurred_at >= sqlc.arg(date_from)::date AND am.occurred_at < sqlc.arg(date_to)::date
ORDER BY am.occurred_at, am.id;

-- name: LedgerCreditCardCharges :many
SELECT c.id, c.name, b.name AS bank_name, (u.name || ' ' || u.lastname)::text AS user_name,
 round(COALESCE(SUM(-m.amount),0),2)::text AS charges_total
FROM credit_cards c JOIN banks b ON b.id=c.bank_id JOIN users u ON u.id=c.user_id
LEFT JOIN credit_card_movements m ON m.credit_card_id=c.id AND m.amount < 0
 AND m.occurred_at >= sqlc.arg(date_from)::date AND m.occurred_at < sqlc.arg(date_to)::date
GROUP BY c.id, b.name, u.name, u.lastname ORDER BY user_name, c.name, c.id;

-- name: LedgerDayTotals :many
SELECT occurred_at::text AS occurred_at,
 round(COALESCE(SUM(amount) FILTER (WHERE amount > 0),0),2)::text AS income_total,
 round(COALESCE(SUM(-amount) FILTER (WHERE amount < 0),0),2)::text AS expense_total
FROM account_movements WHERE occurred_at >= sqlc.arg(date_from)::date AND occurred_at < sqlc.arg(date_to)::date
GROUP BY occurred_at ORDER BY occurred_at;

-- name: LedgerMonthTotals :one
SELECT round(COALESCE(SUM(amount) FILTER (WHERE amount > 0),0),2)::text AS income_total,
 round(COALESCE(SUM(-amount) FILTER (WHERE amount < 0),0),2)::text AS expense_total,
 round(COALESCE(SUM(amount),0),2)::text AS net_total
FROM account_movements WHERE occurred_at >= sqlc.arg(date_from)::date AND occurred_at < sqlc.arg(date_to)::date;
