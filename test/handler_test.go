package handler_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/erisonnicodemos/wex-transactions/internal/handler"
	"github.com/erisonnicodemos/wex-transactions/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// --- Mocks ---

type mockRepo struct {
	saved  *domain.Transaction
	findFn func(uuid.UUID) (*domain.Transaction, error)
}

func (m *mockRepo) Save(t *domain.Transaction) error { m.saved = t; return nil }
func (m *mockRepo) FindByID(id uuid.UUID) (*domain.Transaction, error) {
	if m.findFn != nil {
		return m.findFn(id)
	}
	return nil, &domain.NotFoundError{ID: id.String()}
}

// mockProvider now uses decimal.Decimal — matches the interface signature
type mockProvider struct {
	rate decimal.Decimal
	err  error
}

func (m *mockProvider) FetchExchangeRate(_ string, _ time.Time) (decimal.Decimal, error) {
	return m.rate, m.err
}

func setupRouter(repo domain.TransactionRepository, provider domain.ExchangeRateProvider) *gin.Engine {
	gin.SetMode(gin.TestMode)
	svc := service.NewTransactionService(repo, provider)
	h := handler.NewTransactionHandler(svc)

	r := gin.New()
	v1 := r.Group("/api/v1")
	v1.POST("/transactions", h.Store)
	v1.GET("/transactions/:id", h.Retrieve)
	return r
}

func post(router *gin.Engine, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/v1/transactions",
		strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	router.ServeHTTP(w, req)
	return w
}

// --- Store tests ---

func TestStore_Returns201WithId(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := post(router, `{"description":"Office supplies","transactionDate":"2024-03-10","purchaseAmount":123.45}`)

	assert.Equal(t, http.StatusCreated, w.Code)
	assert.Contains(t, w.Body.String(), "id")
}

func TestStore_RejectsDescriptionOver50Chars(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := post(router, `{"description":"This description is definitely over the fifty character limit","transactionDate":"2024-03-10","purchaseAmount":10.00}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestStore_RejectsNegativeAmount(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := post(router, `{"description":"Refund","transactionDate":"2024-03-10","purchaseAmount":-50.00}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestStore_RejectsInvalidDateFormat(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := post(router, `{"description":"Test","transactionDate":"03/10/2024","purchaseAmount":10.00}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
	assert.Contains(t, w.Body.String(), "transactionDate")
}

func TestStore_RejectsMissingDescription(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := post(router, `{"transactionDate":"2024-03-10","purchaseAmount":10.00}`)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

// --- Retrieve tests ---

func storeAndGetID(t *testing.T, router *gin.Engine) string {
	t.Helper()
	w := post(router, `{"description":"Test","transactionDate":"2024-03-10","purchaseAmount":100.00}`)
	require.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	return resp["id"].(string)
}

func TestRetrieve_ReturnsConvertedTransaction(t *testing.T) {
	repo := &mockRepo{}
	router := setupRouter(repo, &mockProvider{rate: decimal.NewFromFloat(4.97)})
	id := storeAndGetID(t, router)

	repo.findFn = func(_ uuid.UUID) (*domain.Transaction, error) {
		return repo.saved, nil
	}

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/transactions/"+id+"?currency=Brazil-Real", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), "exchangeRate")
	assert.Contains(t, w.Body.String(), "convertedAmount")
}

func TestRetrieve_Returns404ForUnknownId(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/transactions/00000000-0000-0000-0000-000000000000?currency=Brazil-Real", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestRetrieve_Returns422WhenNoRateAvailable(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	stored, _ := domain.NewTransaction("Old", date, decimal.NewFromFloat(50.00))

	repo := &mockRepo{findFn: func(_ uuid.UUID) (*domain.Transaction, error) {
		return stored, nil
	}}
	provider := &mockProvider{
		err: &domain.ExchangeRateUnavailableError{Currency: "Brazil-Real", Date: "2024-03-10"},
	}
	router := setupRouter(repo, provider)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/transactions/"+stored.ID.String()+"?currency=Brazil-Real", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnprocessableEntity, w.Code)
	assert.Contains(t, w.Body.String(), "cannot be converted")
}

func TestRetrieve_Returns503WhenTreasuryIsDown(t *testing.T) {
	date := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	stored, _ := domain.NewTransaction("Test", date, decimal.NewFromFloat(50.00))

	repo := &mockRepo{findFn: func(_ uuid.UUID) (*domain.Transaction, error) {
		return stored, nil
	}}
	provider := &mockProvider{
		err: &domain.ExternalServiceError{Message: "connection refused"},
	}
	router := setupRouter(repo, provider)

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/transactions/"+stored.ID.String()+"?currency=Brazil-Real", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusServiceUnavailable, w.Code)
}

func TestRetrieve_Returns400ForBlankCurrency(t *testing.T) {
	router := setupRouter(&mockRepo{}, &mockProvider{})

	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet,
		"/api/v1/transactions/00000000-0000-0000-0000-000000000000?currency=", nil)
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}
