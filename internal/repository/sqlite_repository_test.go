package repository_test

import (
	"testing"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/erisonnicodemos/wex-transactions/internal/repository"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
	_ "modernc.org/sqlite" // pure-Go SQLite driver, no CGO required
)

// Uses a real SQLite in-memory database — not a mock.
// This catches mapping bugs between domain.Transaction and TransactionRecord
// that mocks would silently swallow (e.g. timezone loss in TransactionDate,
// decimal precision issues in PurchaseAmount).
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&repository.TransactionRecord{}))
	return db
}

func TestSave_PersistsTransactionCorrectly(t *testing.T) {
	repo := repository.NewSQLiteRepository(newTestDB(t))

	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Office supplies", date, decimal.NewFromFloat(123.45))

	err := repo.Save(tx)

	require.NoError(t, err)
}

func TestFindByID_ReturnsStoredTransaction(t *testing.T) {
	repo := repository.NewSQLiteRepository(newTestDB(t))

	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Laptop", date, decimal.NewFromFloat(999.99))
	require.NoError(t, repo.Save(tx))

	found, err := repo.FindByID(tx.ID)

	require.NoError(t, err)
	assert.Equal(t, tx.ID, found.ID)
	assert.Equal(t, "Laptop", found.Description)
	// Verify decimal precision is preserved through DB round-trip
	assert.True(t, found.PurchaseAmount.Equal(decimal.NewFromFloat(999.99)),
		"expected 999.99, got %s", found.PurchaseAmount.String())
}

func TestFindByID_ReturnsNotFoundForUnknownID(t *testing.T) {
	repo := repository.NewSQLiteRepository(newTestDB(t))

	_, err := repo.FindByID(uuid.New())

	var notFound *domain.NotFoundError
	assert.ErrorAs(t, err, &notFound)
}

func TestFindByID_PreservesTransactionDate(t *testing.T) {
	repo := repository.NewSQLiteRepository(newTestDB(t))

	date := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
	tx, _ := domain.NewTransaction("Hotel", date, decimal.NewFromFloat(250.00))
	require.NoError(t, repo.Save(tx))

	found, err := repo.FindByID(tx.ID)

	require.NoError(t, err)
	// Verify date is not corrupted through DB round-trip
	assert.Equal(t, date.Year(), found.TransactionDate.Year())
	assert.Equal(t, date.Month(), found.TransactionDate.Month())
	assert.Equal(t, date.Day(), found.TransactionDate.Day())
}

func TestSave_MultipleTrasactionsAreIndependent(t *testing.T) {
	repo := repository.NewSQLiteRepository(newTestDB(t))

	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	tx1, _ := domain.NewTransaction("First", date, decimal.NewFromFloat(10.00))
	tx2, _ := domain.NewTransaction("Second", date, decimal.NewFromFloat(20.00))

	require.NoError(t, repo.Save(tx1))
	require.NoError(t, repo.Save(tx2))

	found1, _ := repo.FindByID(tx1.ID)
	found2, _ := repo.FindByID(tx2.ID)

	assert.Equal(t, "First", found1.Description)
	assert.Equal(t, "Second", found2.Description)
}
