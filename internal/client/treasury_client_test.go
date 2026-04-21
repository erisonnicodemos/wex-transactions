package client_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/client"
	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func newTestClient(server *httptest.Server) *client.TreasuryClient {
	return client.NewTreasuryClient(server.URL, 5*time.Second)
}

func TestFetchExchangeRate_ReturnsRateWhenAvailable(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{"record_date":"2024-03-01","currency":"Brazil-Real","exchange_rate":"4.97"}]
		}`))
	}))
	defer server.Close()

	rate, err := newTestClient(server).FetchExchangeRate(
		"Brazil-Real", time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	assert.True(t, rate.Equal(decimal.NewFromFloat(4.97)))
}

func TestFetchExchangeRate_ReturnsUnavailableWhenDataEmpty(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"data": []}`))
	}))
	defer server.Close()

	_, err := newTestClient(server).FetchExchangeRate(
		"Brazil-Real", time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC))

	var rateErr *domain.ExchangeRateUnavailableError
	assert.ErrorAs(t, err, &rateErr)
	assert.Contains(t, err.Error(), "cannot be converted")
}

func TestFetchExchangeRate_ReturnsExternalErrorWhenAPIDown(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer server.Close()

	_, err := newTestClient(server).FetchExchangeRate(
		"Brazil-Real", time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC))

	var extErr *domain.ExternalServiceError
	assert.ErrorAs(t, err, &extErr)
}

func TestFetchExchangeRate_UsesMostRecentRateWhenMultipleExist(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [
				{"record_date":"2024-01-01","currency":"Brazil-Real","exchange_rate":"4.80"},
				{"record_date":"2024-03-15","currency":"Brazil-Real","exchange_rate":"5.10"}
			]
		}`))
	}))
	defer server.Close()

	rate, err := newTestClient(server).FetchExchangeRate(
		"Brazil-Real", time.Date(2024, 3, 31, 0, 0, 0, 0, time.UTC))

	require.NoError(t, err)
	assert.True(t, rate.Equal(decimal.NewFromFloat(5.10)),
		"expected 5.10, got %s", rate.String())
}

func TestFetchExchangeRate_HitsCacheOnSecondCall(t *testing.T) {
	callCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{
			"data": [{"record_date":"2024-03-01","currency":"Brazil-Real","exchange_rate":"4.97"}]
		}`))
	}))
	defer server.Close()

	c := newTestClient(server)
	purchaseDate := time.Date(2024, 3, 10, 0, 0, 0, 0, time.UTC)
	_, _ = c.FetchExchangeRate("Brazil-Real", purchaseDate)
	_, _ = c.FetchExchangeRate("Brazil-Real", purchaseDate)

	assert.Equal(t, 1, callCount, "Treasury API should be called only once due to caching")
}
