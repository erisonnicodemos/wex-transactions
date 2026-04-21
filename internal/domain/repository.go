package domain

import "github.com/google/uuid"

// TransactionRepository is the port for persisting and retrieving transactions.
// Swapping SQLite for PostgreSQL requires only a new implementation — no service changes.
type TransactionRepository interface {
	Save(t *Transaction) error
	FindByID(id uuid.UUID) (*Transaction, error)
}
