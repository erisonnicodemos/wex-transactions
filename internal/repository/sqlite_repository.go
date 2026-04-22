package repository

import (
	"errors"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// TransactionRecord is the GORM model. Exported for AutoMigrate in main.
// Amount is stored as string — float64 column would reintroduce precision loss.
type TransactionRecord struct {
	ID              string    `gorm:"primaryKey"`
	Description     string    `gorm:"not null;size:50"`
	TransactionDate time.Time `gorm:"not null"`
	PurchaseAmount  string    `gorm:"not null"`
}

func (TransactionRecord) TableName() string { return "transactions" }

type SQLiteRepository struct {
	db *gorm.DB
}

func NewSQLiteRepository(db *gorm.DB) *SQLiteRepository {
	return &SQLiteRepository{db: db}
}

func (r *SQLiteRepository) Save(t *domain.Transaction) error {
	return r.db.Create(&TransactionRecord{
		ID:              t.ID.String(),
		Description:     t.Description,
		TransactionDate: t.TransactionDate,
		PurchaseAmount:  t.PurchaseAmount.String(),
	}).Error
}

func (r *SQLiteRepository) FindByID(id uuid.UUID) (*domain.Transaction, error) {
	var record TransactionRecord
	if err := r.db.First(&record, "id = ?", id.String()).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, &domain.NotFoundError{ID: id.String()}
		}
		return nil, err
	}

	parsedID, _ := uuid.Parse(record.ID)
	amount, err := decimal.NewFromString(record.PurchaseAmount)
	if err != nil {
		return nil, err
	}

	return &domain.Transaction{
		ID:              parsedID,
		Description:     record.Description,
		TransactionDate: record.TransactionDate,
		PurchaseAmount:  amount,
	}, nil
}
