package domain

import (
	"fmt"
	"strconv"
	"strings"
)

func ParseAmountCents(amount string) (int64, error) {
	amount = strings.TrimSpace(amount)
	if amount == "" {
		return 0, ErrInvalidAmount
	}

	whole, fraction, ok := strings.Cut(amount, ".")
	if !ok {
		fraction = ""
	}
	if whole == "" || strings.HasPrefix(whole, "-") || len(fraction) > 2 {
		return 0, ErrInvalidAmount
	}
	if !allDigits(whole) || (fraction != "" && !allDigits(fraction)) {
		return 0, ErrInvalidAmount
	}

	wholeCents, err := strconv.ParseInt(whole, 10, 64)
	if err != nil {
		return 0, ErrInvalidAmount
	}
	for len(fraction) < 2 {
		fraction += "0"
	}
	fractionCents := int64(0)
	if fraction != "" {
		fractionCents, err = strconv.ParseInt(fraction, 10, 64)
		if err != nil {
			return 0, ErrInvalidAmount
		}
	}

	cents := wholeCents*100 + fractionCents
	if cents <= 0 {
		return 0, ErrInvalidAmount
	}
	return cents, nil
}

func FormatAmountCents(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}
