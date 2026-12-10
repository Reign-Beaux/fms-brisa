-- +goose Up
INSERT INTO users (id, name, lastname) VALUES
    (gen_random_uuid(), 'Saul Antonio', 'Morquecho Cela'),
    (gen_random_uuid(), 'Brenda Lizbeth', 'Vazquez Tolentino');
INSERT INTO accounts (id, account_type, user_id, bank_id, account_number)
VALUES (gen_random_uuid(), 'cash', NULL, NULL, NULL);
INSERT INTO movement_types (id, name, applies_to, direction, is_credit_card_payment) VALUES
    (gen_random_uuid(), 'Egreso por Pago a TDC', 'account', 'expense', true),
    (gen_random_uuid(), 'Pago a TDC', 'credit_card', 'income', true);

-- +goose Down
DELETE FROM movement_types WHERE is_credit_card_payment;
DELETE FROM accounts WHERE account_type = 'cash';
DELETE FROM users WHERE (name, lastname) IN (('Saul Antonio', 'Morquecho Cela'), ('Brenda Lizbeth', 'Vazquez Tolentino'));
