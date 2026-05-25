package domain

import "errors"

var (
	ErrInvalidAmount        = errors.New("amount must be a positive decimal with up to two fractional digits")
	ErrInvalidDate          = errors.New("date must be a valid calendar date")
	ErrInvalidDescription   = errors.New("description is required")
	ErrInvalidPaymentMethod = errors.New("payment method is not supported")
	ErrInvalidPeriod        = errors.New("start date must be before or equal to end date")
	ErrInvalidID            = errors.New("id must be a positive integer")
)
