package domain_test

import (
	"testing"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransaction_valid(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, err := domain.NewTransaction("Office supplies", date, decimal.NewFromFloat(123.45))

	require.NoError(t, err)
	assert.Equal(t, "Office supplies", tx.Description)
	assert.True(t, tx.PurchaseAmount.Equal(decimal.NewFromFloat(123.45)))
	assert.NotEmpty(t, tx.ID)
}

func TestNewTransaction_emptyDescription(t *testing.T) {
	_, err := domain.NewTransaction("", time.Now(), decimal.NewFromFloat(10.00))
	assert.EqualError(t, err, "description is required")
}

func TestNewTransaction_descriptionTooLong(t *testing.T) {
	_, err := domain.NewTransaction(
		"This description is definitely over the fifty character limit",
		time.Now(), decimal.NewFromFloat(10.00))
	assert.ErrorContains(t, err, "50 characters")
}

func TestNewTransaction_negativeAmount(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(-10.00))
	assert.ErrorContains(t, err, "positive")
}

func TestNewTransaction_zeroAmount(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.Zero)
	assert.ErrorContains(t, err, "positive")
}

func TestNewTransaction_tooManyDecimalPlaces(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(10.999))
	assert.ErrorContains(t, err, "2 decimal places")
}

func TestNewTransaction_oneDecimalPlaceOk(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(10.9))
	assert.NoError(t, err)
}

func TestNewTransaction_twoDecimalPlacesOk(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(10.45))
	assert.NoError(t, err)
}

func TestConvert_roundsHalfUp(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Coffee", date, decimal.NewFromFloat(5.00))

	// 5.00 * 4.9713 = 24.8565 → 24.86
	result := tx.Convert("Brazil-Real", decimal.NewFromFloat(4.9713))

	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(24.86)),
		"got %s", result.ConvertedAmount)
}

func TestConvert_correctMultiplication(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Laptop", date, decimal.NewFromFloat(1000.00))

	result := tx.Convert("Brazil-Real", decimal.NewFromFloat(4.97))

	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(4970.00)))
}

// float64 would give 4971.299999... here — decimal gives 4971.30
func TestConvert_decimalPrecision(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Precision", date, decimal.NewFromFloat(1000.00))

	result := tx.Convert("Brazil-Real", decimal.NewFromFloat(4.9713))

	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(4971.30)),
		"got %s", result.ConvertedAmount)
}
