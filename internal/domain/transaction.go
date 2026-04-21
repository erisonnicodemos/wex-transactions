package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Transaction represents a purchase transaction stored in USD.
// This is the core domain entity — no dependency on any framework,
// database, or HTTP concern. Business rules live here.
//
// decimal.Decimal is used for all monetary values instead of float64.
// float64 has binary representation issues that cause precision loss
// in financial arithmetic (e.g. 1000.00 * 4.9713 = 4971.299999999999).
// In a payments context, this is not acceptable.
type Transaction struct {
	ID              uuid.UUID       `json:"id"`
	Description     string          `json:"description"`
	TransactionDate time.Time       `json:"transactionDate"`
	PurchaseAmount  decimal.Decimal `json:"purchaseAmountUsd"`
}

// ConvertedTransaction is the read model for currency conversion responses.
// Not persisted — computed on the fly from a Transaction + exchange rate.
type ConvertedTransaction struct {
	ID              uuid.UUID       `json:"id"`
	Description     string          `json:"description"`
	TransactionDate time.Time       `json:"transactionDate"`
	PurchaseAmount  decimal.Decimal `json:"purchaseAmountUsd"`
	Currency        string          `json:"currency"`
	ExchangeRate    decimal.Decimal `json:"exchangeRate"`
	ConvertedAmount decimal.Decimal `json:"convertedAmount"`
}

// NewTransaction creates and validates a new Transaction.
// Validation lives in the domain — not in the HTTP handler.
func NewTransaction(description string, date time.Time, amount decimal.Decimal) (*Transaction, error) {
	if err := validateDescription(description); err != nil {
		return nil, err
	}
	if err := validateAmount(amount); err != nil {
		return nil, err
	}

	return &Transaction{
		ID:              uuid.New(),
		Description:     description,
		TransactionDate: date,
		// Store rounded to cent — requirement: "rounded to the nearest cent"
		PurchaseAmount: amount.Round(2),
	}, nil
}

// Convert applies an exchange rate and returns a ConvertedTransaction.
// HALF_UP rounding to nearest cent, per requirement.
func (t *Transaction) Convert(currency string, rate decimal.Decimal) ConvertedTransaction {
	converted := t.PurchaseAmount.Mul(rate).Round(2)
	return ConvertedTransaction{
		ID:              t.ID,
		Description:     t.Description,
		TransactionDate: t.TransactionDate,
		PurchaseAmount:  t.PurchaseAmount,
		Currency:        currency,
		ExchangeRate:    rate,
		ConvertedAmount: converted,
	}
}

func validateDescription(d string) error {
	if d == "" {
		return errors.New("description is required")
	}
	if len([]rune(d)) > 50 {
		return errors.New("description must not exceed 50 characters")
	}
	return nil
}

func validateAmount(a decimal.Decimal) error {
	if a.LessThanOrEqual(decimal.Zero) {
		return errors.New("purchase amount must be a positive value")
	}
	// Reject more than 2 decimal places.
	// decimal.Exponent() returns negative scale: -2 means 2 decimal places.
	// e.g. 10.999 has exponent -3 → rejected
	if a.Exponent() < -2 {
		return errors.New("purchase amount must have at most 2 decimal places")
	}
	return nil
}
