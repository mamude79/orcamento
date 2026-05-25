package domain

import "time"

type PeriodFilter struct {
	StartDate time.Time
	EndDate   time.Time
}

func NewPeriodFilter(startDate, endDate time.Time) (PeriodFilter, error) {
	if startDate.IsZero() || endDate.IsZero() {
		return PeriodFilter{}, ErrInvalidDate
	}
	if startDate.After(endDate) {
		return PeriodFilter{}, ErrInvalidPeriod
	}
	return PeriodFilter{StartDate: startDate, EndDate: endDate}, nil
}
