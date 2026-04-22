package domain

import (
	"time"

	"github.com/shopspring/decimal"
)

type ExchangeRateProvider interface {
	FetchExchangeRate(currency string, purchaseDate time.Time) (decimal.Decimal, error)
}
