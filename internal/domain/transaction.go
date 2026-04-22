package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Transaction is a purchase in USD. Core entity — no framework deps.
//
// We use decimal.Decimal instead of float64 because float64 loses precision
// in multiplication (e.g. 1000.00 * 4.9713 gives 4971.299999...).
// In a payments context that's a hard no.
type Transaction struct {
	ID              uuid.UUID       `json:"id"`
	Description     string          `json:"description"`
	TransactionDate time.Time       `json:"transactionDate"`
	PurchaseAmount  decimal.Decimal `json:"purchaseAmountUsd"`
}

// ConvertedTransaction is built on the fly from a Transaction + rate.
// It's never stored — just returned to the caller.
type ConvertedTransaction struct {
	ID              uuid.UUID       `json:"id"`
	Description     string          `json:"description"`
	TransactionDate time.Time       `json:"transactionDate"`
	PurchaseAmount  decimal.Decimal `json:"purchaseAmountUsd"`
	Currency        string          `json:"currency"`
	ExchangeRate    decimal.Decimal `json:"exchangeRate"`
	ConvertedAmount decimal.Decimal `json:"convertedAmount"`
}

func NewTransaction(description string, date time.Time, amount decimal.Decimal) (*Transaction, error) {
	if description == "" {
		return nil, errors.New("description is required")
	}
	if len([]rune(description)) > 50 {
		return nil, errors.New("description must not exceed 50 characters")
	}
	if amount.LessThanOrEqual(decimal.Zero) {
		return nil, errors.New("purchase amount must be a positive value")
	}
	// decimal.Exponent() returns negative scale: -3 means 3 decimal places
	if amount.Exponent() < -2 {
		return nil, errors.New("purchase amount must have at most 2 decimal places")
	}

	return &Transaction{
		ID:              uuid.New(),
		Description:     description,
		TransactionDate: date,
		PurchaseAmount:  amount.Round(2),
	}, nil
}

// Convert multiplies by the rate and rounds to nearest cent (HALF_UP).
func (t *Transaction) Convert(currency string, rate decimal.Decimal) ConvertedTransaction {
	return ConvertedTransaction{
		ID:              t.ID,
		Description:     t.Description,
		TransactionDate: t.TransactionDate,
		PurchaseAmount:  t.PurchaseAmount,
		Currency:        currency,
		ExchangeRate:    rate,
		ConvertedAmount: t.PurchaseAmount.Mul(rate).Round(2),
	}
}
