package domain

import "fmt"

// NotFoundError is returned when a transaction does not exist.
// Using typed errors allows handlers to map them to the correct HTTP status
// without coupling the domain to HTTP concerns.
type NotFoundError struct {
	ID string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("transaction not found: %s", e.ID)
}

// ExchangeRateUnavailableError is returned when no rate exists within 6 months.
// This is a business rule violation — not a system error.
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

// ExternalServiceError wraps failures from external dependencies (e.g. Treasury API).
type ExternalServiceError struct {
	Message string
}

func (e *ExternalServiceError) Error() string {
	return fmt.Sprintf("external service error: %s", e.Message)
}
