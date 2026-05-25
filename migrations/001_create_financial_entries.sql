CREATE TABLE IF NOT EXISTS financial_entries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  amount_cents INTEGER NOT NULL CHECK (amount_cents > 0),
  occurred_on TEXT NOT NULL,
  description TEXT NOT NULL CHECK (length(trim(description)) > 0),
  payment_method TEXT NOT NULL CHECK (
    payment_method IN ('credit_card', 'pix', 'boleto')
  ),
  created_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP,
  updated_at TEXT NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_financial_entries_occurred_on
  ON financial_entries (occurred_on);
