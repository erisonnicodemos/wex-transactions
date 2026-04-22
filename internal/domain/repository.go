package domain

import "github.com/google/uuid"

type TransactionRepository interface {
	Save(t *Transaction) error
	FindByID(id uuid.UUID) (*Transaction, error)
}
