-- name: CreateFinancialEntry :one
INSERT INTO financial_entries (
  amount_cents,
  occurred_on,
  description,
  payment_method
) VALUES (
  ?,
  ?,
  ?,
  ?
)
RETURNING id, amount_cents, occurred_on, description, payment_method, created_at, updated_at;

-- name: ListFinancialEntriesByPeriod :many
SELECT id, amount_cents, occurred_on, description, payment_method, created_at, updated_at
FROM financial_entries
WHERE occurred_on >= ? AND occurred_on <= ?
ORDER BY occurred_on, id;

-- name: GetFinancialEntry :one
SELECT id, amount_cents, occurred_on, description, payment_method, created_at, updated_at
FROM financial_entries
WHERE id = ?;
