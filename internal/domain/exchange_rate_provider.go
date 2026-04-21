package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

// ExchangeRateProvider is the port for fetching exchange rates.
// The service depends on this interface — not on any HTTP client implementation.
// Swapping the Treasury API for another provider requires only a new implementation.
type ExchangeRateProvider interface {
	FetchExchangeRate(currency string, purchaseDate time.Time) (decimal.Decimal, error)
}
