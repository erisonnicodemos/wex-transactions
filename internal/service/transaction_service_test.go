package service_test

import (
	"errors"
	"testing"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/erisonnicodemos/wex-transactions/internal/service"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type mockRepo struct {
	saved  *domain.Transaction
	findFn func(id uuid.UUID) (*domain.Transaction, error)
}

func (m *mockRepo) Save(t *domain.Transaction) error { m.saved = t; return nil }
func (m *mockRepo) FindByID(id uuid.UUID) (*domain.Transaction, error) {
	return m.findFn(id)
}

type mockProvider struct {
	rate decimal.Decimal
	err  error
}

func (m *mockProvider) FetchExchangeRate(_ string, _ time.Time) (decimal.Decimal, error) {
	return m.rate, m.err
}

func TestStore_savesAndReturns(t *testing.T) {
	repo := &mockRepo{}
	svc := service.NewTransactionService(repo, &mockProvider{})

	tx, err := svc.Store("Office supplies", time.Now(), decimal.NewFromFloat(99.99))

	require.NoError(t, err)
	assert.Equal(t, "Office supplies", tx.Description)
	assert.NotNil(t, repo.saved)
}

func TestRetrieve_convertsCorrectly(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	stored, _ := domain.NewTransaction("Hotel", date, decimal.NewFromFloat(100.00))

	repo := &mockRepo{findFn: func(_ uuid.UUID) (*domain.Transaction, error) {
		return stored, nil
	}}
	svc := service.NewTransactionService(repo, &mockProvider{rate: decimal.NewFromFloat(5.00)})

	result, err := svc.Retrieve(stored.ID, "Brazil-Real")

	require.NoError(t, err)
	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(500.00)))
}

func TestRetrieve_roundsHalfUp(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	stored, _ := domain.NewTransaction("Book", date, decimal.NewFromFloat(10.00))

	repo := &mockRepo{findFn: func(_ uuid.UUID) (*domain.Transaction, error) {
		return stored, nil
	}}
	// 10.00 * 4.9713 = 49.713 → 49.71
	svc := service.NewTransactionService(repo, &mockProvider{rate: decimal.NewFromFloat(4.9713)})

	result, err := svc.Retrieve(stored.ID, "Brazil-Real")

	require.NoError(t, err)
	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(49.71)),
		"got %s", result.ConvertedAmount)
}

func TestRetrieve_notFound(t *testing.T) {
	repo := &mockRepo{findFn: func(id uuid.UUID) (*domain.Transaction, error) {
		return nil, &domain.NotFoundError{ID: id.String()}
	}}
	svc := service.NewTransactionService(repo, &mockProvider{})

	_, err := svc.Retrieve(uuid.New(), "Brazil-Real")

	var notFound *domain.NotFoundError
	assert.True(t, errors.As(err, &notFound))
}

func TestRetrieve_rateUnavailable(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	stored, _ := domain.NewTransaction("Old", date, decimal.NewFromFloat(50.00))

	repo := &mockRepo{findFn: func(_ uuid.UUID) (*domain.Transaction, error) {
		return stored, nil
	}}
	provider := &mockProvider{
		err: &domain.ExchangeRateUnavailableError{Currency: "Brazil-Real", Date: "2024-03-10"},
	}
	svc := service.NewTransactionService(repo, provider)

	_, err := svc.Retrieve(stored.ID, "Brazil-Real")

	var rateErr *domain.ExchangeRateUnavailableError
	assert.True(t, errors.As(err, &rateErr))
}
