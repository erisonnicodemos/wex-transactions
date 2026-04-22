package service

import (
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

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

// Retrieve intentionally has no DB transaction wrapping the HTTP call.
// Holding a connection open during a Treasury call (up to 10s) under load
// will drain the connection pool and take the whole app down.
// The repo call uses its own short-lived transaction and releases before we hit the network.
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
