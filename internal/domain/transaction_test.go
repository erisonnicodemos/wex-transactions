package domain_test

import (
	"testing"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewTransaction_ValidInput(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, err := domain.NewTransaction("Office supplies", date, decimal.NewFromFloat(123.45))

	require.NoError(t, err)
	assert.Equal(t, "Office supplies", tx.Description)
	assert.True(t, tx.PurchaseAmount.Equal(decimal.NewFromFloat(123.45)))
	assert.NotEmpty(t, tx.ID)
}

func TestNewTransaction_RejectsEmptyDescription(t *testing.T) {
	_, err := domain.NewTransaction("", time.Now(), decimal.NewFromFloat(10.00))
	assert.EqualError(t, err, "description is required")
}

func TestNewTransaction_RejectsDescriptionOver50Chars(t *testing.T) {
	_, err := domain.NewTransaction(
		"This description is definitely over the fifty character limit",
		time.Now(), decimal.NewFromFloat(10.00))
	assert.ErrorContains(t, err, "50 characters")
}

func TestNewTransaction_RejectsNegativeAmount(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(-10.00))
	assert.ErrorContains(t, err, "positive")
}

func TestNewTransaction_RejectsZeroAmount(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.Zero)
	assert.ErrorContains(t, err, "positive")
}

func TestNewTransaction_RejectsMoreThanTwoDecimalPlaces(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(10.999))
	assert.ErrorContains(t, err, "2 decimal places")
}

func TestNewTransaction_AcceptsOneDecimalPlace(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(10.9))
	assert.NoError(t, err)
}

func TestNewTransaction_AcceptsTwoDecimalPlaces(t *testing.T) {
	_, err := domain.NewTransaction("Valid", time.Now(), decimal.NewFromFloat(10.45))
	assert.NoError(t, err)
}

func TestTransaction_Convert_RoundsHalfUp(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Coffee", date, decimal.NewFromFloat(5.00))

	// 5.00 * 4.9713 = 24.8565 → rounds to 24.86
	result := tx.Convert("Brazil-Real", decimal.NewFromFloat(4.9713))

	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(24.86)),
		"expected 24.86, got %s", result.ConvertedAmount.String())
}

func TestTransaction_Convert_CorrectValues(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Laptop", date, decimal.NewFromFloat(1000.00))

	result := tx.Convert("Brazil-Real", decimal.NewFromFloat(4.97))

	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(4970.00)))
}

// Precision test — the main reason we use decimal over float64.
// float64: 1000.00 * 4.9713 = 4971.299999999999 (precision loss)
// decimal: 1000.00 * 4.9713 = 4971.30 (exact)
func TestTransaction_Convert_DecimalPrecisionOverFloat64(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Precision test", date, decimal.NewFromFloat(1000.00))

	result := tx.Convert("Brazil-Real", decimal.NewFromFloat(4.9713))

	assert.True(t, result.ConvertedAmount.Equal(decimal.NewFromFloat(4971.30)),
		"expected 4971.30, got %s", result.ConvertedAmount.String())
}
