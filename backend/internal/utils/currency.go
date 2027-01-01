package utils

import (
	"errors"
	"fmt"

	"scaffold/internal/models"
)

func Convertv2(from models.Currency, usdToKhr, value float64) (float64, error) {
	if usdToKhr <= 0 {
		return 0, errors.New("exchange rate must be greater than 0")
	}
	switch from {
	case models.CurrencyUSD:
		return value * usdToKhr, nil
	case models.CurrencyKHR:
		return value / usdToKhr, nil
	default:
		return 0, fmt.Errorf("unsupported currency: %v", from)
	}
}

func Convert(amount float64, from, to models.Currency, rate float64) (float64, error) {
	if (from != "USD" && from != "KHR") || rate <= 0 {
		return 0, errors.New("invalid currency")
	}
	switch {
	case from == to:
		return Round2(amount), nil
	case from == "USD":
		return Round2(amount * rate), nil
	default:
		return Round2(amount / rate), nil
	}
}
