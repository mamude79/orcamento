# Data Model: Personal Finance API MVP

## Entity: FinancialEntry

Represents one personal finance expense.

### Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `id` | integer | yes | Database-generated identifier. |
| `amount_cents` | integer | yes | Positive amount in minor currency units. |
| `occurred_on` | date | yes | Expense occurrence date used for period filters. |
| `description` | text | yes | Non-empty human-readable description. |
| `payment_method` | enum text | yes | One of `credit_card`, `pix`, `boleto`. |
| `created_at` | timestamp | yes | Set when the entry is created. |
| `updated_at` | timestamp | yes | Set when the entry is created and on later updates. |

### Validation Rules

- `amount_cents` MUST be greater than zero.
- API input amount MUST be parseable into integer cents without precision loss.
- `occurred_on` MUST be present and parseable as a calendar date.
- `description` MUST be present after trimming whitespace.
- `payment_method` MUST be one of `credit_card`, `pix`, or `boleto`.
- `id` path values MUST identify an existing entry for detail retrieval.

### Relationships

None for this MVP. Payment method is represented as a constrained value on the
entry rather than a separate table.

### State Transitions

- Created: a valid request inserts the entry and sets `created_at` and
  `updated_at`.
- Read: listing and detail retrieval do not mutate state.
- Update/delete: outside this MVP.

## Value Object: PeriodFilter

Represents the date interval for list queries.

### Fields

| Field | Type | Required | Notes |
|-------|------|----------|-------|
| `start_date` | date | yes | Inclusive lower boundary. |
| `end_date` | date | yes | Inclusive upper boundary. |

### Validation Rules

- `start_date` and `end_date` MUST both be present.
- `start_date` MUST be less than or equal to `end_date`.
- Entries dated on either boundary MUST be included.

## SQLite Schema Draft

```sql
CREATE TABLE financial_entries (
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

CREATE INDEX idx_financial_entries_occurred_on
  ON financial_entries (occurred_on);
```

## Query Set for SQLC

- `CreateFinancialEntry`: insert a validated financial entry and return the
  stored row.
- `ListFinancialEntriesByPeriod`: return entries where `occurred_on` is between
  inclusive start and end dates, ordered by `occurred_on` then `id`.
- `GetFinancialEntry`: return one entry by `id`.
