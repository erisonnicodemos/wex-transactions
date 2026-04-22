package domain

import "fmt"

type NotFoundError struct {
	ID string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("transaction not found: %s", e.ID)
}

// ExchangeRateUnavailableError means no Treasury rate exists within
// 6 months of the purchase date — business rule, not a system failure.
type ExchangeRateUnavailableError struct {
	Currency string
	Date     string
}

func (e *ExchangeRateUnavailableError) Error() string {
	return fmt.Sprintf(
		"no exchange rate available for currency '%s' within 6 months of %s. "+
			"The purchase cannot be converted to the target currency.",
		e.Currency, e.Date,
	)
}

type ExternalServiceError struct {
	Message string
}

func (e *ExternalServiceError) Error() string {
	return fmt.Sprintf("external service error: %s", e.Message)
}
