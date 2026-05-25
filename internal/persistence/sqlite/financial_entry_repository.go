package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"orcamento/internal/domain"
	"orcamento/internal/persistence/sqlc"
	"orcamento/internal/service"
)

const dateLayout = "2006-01-02"

type FinancialEntryRepository struct {
	queries *sqlc.Queries
}

func NewFinancialEntryRepository(db sqlc.DBTX) *FinancialEntryRepository {
	return &FinancialEntryRepository{queries: sqlc.New(db)}
}

func (r *FinancialEntryRepository) Create(ctx context.Context, entry domain.NewFinancialEntry) (domain.FinancialEntry, error) {
	row, err := r.queries.CreateFinancialEntry(ctx, sqlc.CreateFinancialEntryParams{
		AmountCents:   entry.AmountCents,
		OccurredOn:    entry.OccurredOn.Format(dateLayout),
		Description:   entry.Description,
		PaymentMethod: string(entry.PaymentMethod),
	})
	if err != nil {
		return domain.FinancialEntry{}, fmt.Errorf("create financial entry: %w", err)
	}
	return mapFinancialEntry(row)
}

func (r *FinancialEntryRepository) ListByPeriod(ctx context.Context, filter domain.PeriodFilter) ([]domain.FinancialEntry, error) {
	rows, err := r.queries.ListFinancialEntriesByPeriod(ctx, sqlc.ListFinancialEntriesByPeriodParams{
		OccurredOn:   filter.StartDate.Format(dateLayout),
		OccurredOn_2: filter.EndDate.Format(dateLayout),
	})
	if err != nil {
		return nil, fmt.Errorf("list financial entries by period: %w", err)
	}

	entries := make([]domain.FinancialEntry, 0, len(rows))
	for _, row := range rows {
		entry, err := mapFinancialEntry(row)
		if err != nil {
			return nil, err
		}
		entries = append(entries, entry)
	}
	return entries, nil
}

func (r *FinancialEntryRepository) GetByID(ctx context.Context, id int64) (domain.FinancialEntry, error) {
	row, err := r.queries.GetFinancialEntry(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return domain.FinancialEntry{}, service.ErrNotFound
	}
	if err != nil {
		return domain.FinancialEntry{}, fmt.Errorf("get financial entry: %w", err)
	}
	return mapFinancialEntry(row)
}

func mapFinancialEntry(row sqlc.FinancialEntry) (domain.FinancialEntry, error) {
	occurredOn, err := time.Parse(dateLayout, row.OccurredOn)
	if err != nil {
		return domain.FinancialEntry{}, fmt.Errorf("parse occurred_on: %w", err)
	}
	createdAt, err := parseSQLiteTimestamp(row.CreatedAt)
	if err != nil {
		return domain.FinancialEntry{}, fmt.Errorf("parse created_at: %w", err)
	}
	updatedAt, err := parseSQLiteTimestamp(row.UpdatedAt)
	if err != nil {
		return domain.FinancialEntry{}, fmt.Errorf("parse updated_at: %w", err)
	}

	return domain.FinancialEntry{
		ID:            row.ID,
		AmountCents:   row.AmountCents,
		OccurredOn:    occurredOn,
		Description:   row.Description,
		PaymentMethod: domain.PaymentMethod(row.PaymentMethod),
		CreatedAt:     createdAt,
		UpdatedAt:     updatedAt,
	}, nil
}

func parseSQLiteTimestamp(value string) (time.Time, error) {
	layouts := []string{
		"2006-01-02 15:04:05",
		time.RFC3339,
	}
	for _, layout := range layouts {
		parsed, err := time.Parse(layout, value)
		if err == nil {
			return parsed, nil
		}
	}
	return time.Time{}, fmt.Errorf("unsupported timestamp format %q", value)
}
