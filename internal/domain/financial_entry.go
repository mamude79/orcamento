package domain

import "time"

type PaymentMethod string

const (
	PaymentMethodCreditCard PaymentMethod = "credit_card"
	PaymentMethodPIX        PaymentMethod = "pix"
	PaymentMethodBoleto     PaymentMethod = "boleto"
)

func (m PaymentMethod) Valid() bool {
	switch m {
	case PaymentMethodCreditCard, PaymentMethodPIX, PaymentMethodBoleto:
		return true
	default:
		return false
	}
}

type FinancialEntry struct {
	ID            int64
	AmountCents   int64
	OccurredOn    time.Time
	Description   string
	PaymentMethod PaymentMethod
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type NewFinancialEntry struct {
	AmountCents   int64
	OccurredOn    time.Time
	Description   string
	PaymentMethod PaymentMethod
}
