package handler

import (
	"errors"
	"net/http"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/erisonnicodemos/wex-transactions/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionHandler struct {
	svc *service.TransactionService
}

func NewTransactionHandler(svc *service.TransactionService) *TransactionHandler {
	return &TransactionHandler{svc: svc}
}

type storeRequest struct {
	Description     string          `json:"description"     binding:"required,max=50"`
	TransactionDate string          `json:"transactionDate" binding:"required"`
	PurchaseAmount  decimal.Decimal `json:"purchaseAmount"  binding:"required"`
}

// Store godoc
// @Summary     Store a purchase transaction
// @Description Accepts a purchase transaction in USD and persists it with a unique identifier.
// @Tags        transactions
// @Accept      json
// @Produce     json
// @Param       request body     storeRequest true "Purchase transaction"
// @Success     201     {object} domain.Transaction
// @Failure     400     {object} problemDetail
// @Router      /api/v1/transactions [post]
func (h *TransactionHandler) Store(c *gin.Context) {
	var req storeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, newValidationProblem(err.Error()))
		return
	}

	date, err := time.Parse("2006-01-02", req.TransactionDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, newValidationProblem(
			"transactionDate must be a valid date in format yyyy-MM-dd"))
		return
	}

	t, err := h.svc.Store(req.Description, date, req.PurchaseAmount)
	if err != nil {
		c.JSON(http.StatusBadRequest, newValidationProblem(err.Error()))
		return
	}

	c.JSON(http.StatusCreated, t)
}

// Retrieve godoc
// @Summary     Retrieve a transaction with currency conversion
// @Description Returns the stored transaction converted to the specified currency using the US Treasury exchange rate active on the purchase date (within the last 6 months).
// @Tags        transactions
// @Produce     json
// @Param       id       path     string true  "Transaction UUID"
// @Param       currency query    string true  "Currency label as used in the Treasury API (e.g. Brazil-Real)"
// @Success     200      {object} domain.ConvertedTransaction
// @Failure     400      {object} problemDetail
// @Failure     404      {object} problemDetail
// @Failure     422      {object} problemDetail
// @Failure     503      {object} problemDetail
// @Router      /api/v1/transactions/{id} [get]
func (h *TransactionHandler) Retrieve(c *gin.Context) {
	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		c.JSON(http.StatusBadRequest, newValidationProblem("id must be a valid UUID"))
		return
	}

	currency := c.Query("currency")
	if currency == "" {
		c.JSON(http.StatusBadRequest, newValidationProblem("currency must not be blank"))
		return
	}

	converted, err := h.svc.Retrieve(id, currency)
	if err != nil {
		c.JSON(mapError(err))
		return
	}

	c.JSON(http.StatusOK, converted)
}

// mapError maps domain errors to HTTP status codes.
// Single place in the codebase that knows both domain errors and HTTP.
func mapError(err error) (int, any) {
	var notFound *domain.NotFoundError
	if errors.As(err, &notFound) {
		return http.StatusNotFound, newProblem(
			"urn:wex:error:transaction-not-found",
			"Transaction Not Found",
			http.StatusNotFound,
			err.Error(),
		)
	}

	var rateUnavailable *domain.ExchangeRateUnavailableError
	if errors.As(err, &rateUnavailable) {
		return http.StatusUnprocessableEntity, newProblem(
			"urn:wex:error:exchange-rate-unavailable",
			"Exchange Rate Unavailable",
			http.StatusUnprocessableEntity,
			err.Error(),
		)
	}

	var external *domain.ExternalServiceError
	if errors.As(err, &external) {
		return http.StatusServiceUnavailable, newProblem(
			"urn:wex:error:exchange-service-unavailable",
			"External Service Unavailable",
			http.StatusServiceUnavailable,
			"Currency exchange service is temporarily unavailable. Please try again later.",
		)
	}

	return http.StatusInternalServerError, newProblem(
		"urn:wex:error:internal",
		"Internal Server Error",
		http.StatusInternalServerError,
		"An unexpected error occurred.",
	)
}
