package service

import (
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// TransactionService orchestrates the two use cases.
// Depends only on interfaces — no GORM, no HTTP, no framework.
type TransactionService struct {
	repo     domain.TransactionRepository
	provider domain.ExchangeRateProvider
}

func NewTransactionService(
	repo domain.TransactionRepository,
	provider domain.ExchangeRateProvider,
) *TransactionService {
	return &TransactionService{repo: repo, provider: provider}
}

func (s *TransactionService) Store(description string, date time.Time, amount decimal.Decimal) (*domain.Transaction, error) {
	t, err := domain.NewTransaction(description, date, amount)
	if err != nil {
		return nil, err
	}
	if err := s.repo.Save(t); err != nil {
		return nil, err
	}
	return t, nil
}

// Retrieve fetches the transaction and converts it to the requested currency.
//
// No DB transaction wrapping the external call — intentional.
// Holding a connection open during an HTTP call (up to 10s timeout)
// exhausts the connection pool under load. The DB read completes
// and releases its connection before FetchExchangeRate is called.
func (s *TransactionService) Retrieve(id uuid.UUID, currency string) (*domain.ConvertedTransaction, error) {
	t, err := s.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	rate, err := s.provider.FetchExchangeRate(currency, t.TransactionDate)
	if err != nil {
		return nil, err
	}

	converted := t.Convert(currency, rate)
	return &converted, nil
}
