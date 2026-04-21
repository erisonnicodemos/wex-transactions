package client

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"sort"
	"time"

	"github.com/erisonnicodemos/wex-transactions/internal/domain"
	gocache "github.com/patrickmn/go-cache"
	"github.com/shopspring/decimal"
)

const dateLayout = "2006-01-02"

type treasuryResponse struct {
	Data []struct {
		RecordDate   string `json:"record_date"`
		Currency     string `json:"currency"`
		ExchangeRate string `json:"exchange_rate"`
	} `json:"data"`
}

// TreasuryClient implements domain.ExchangeRateProvider.
// Uses Go's net/http directly — no wrapper framework needed for a single endpoint.
// Explicit timeout is set on the http.Client.
//
// Treasury publishes rates quarterly — once published, a rate never changes.
// Caching avoids redundant external calls for the same currency+date lookup.
// Current provider: go-cache (in-memory, no external dependency).
// Production swap: introduce a Cache interface, implement with Redis.
// TreasuryClient stays untouched.
type TreasuryClient struct {
	httpClient *http.Client
	baseURL    string
	cache      *gocache.Cache
}

func NewTreasuryClient(baseURL string, timeout time.Duration) *TreasuryClient {
	return &TreasuryClient{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    baseURL,
		// 24h TTL — conservative. Rates are quarterly and immutable after publication.
		cache: gocache.New(24*time.Hour, 1*time.Hour),
	}
}

func (c *TreasuryClient) FetchExchangeRate(currency string, purchaseDate time.Time) (decimal.Decimal, error) {
	cacheKey := fmt.Sprintf("%s_%s", currency, purchaseDate.Format(dateLayout))

	if cached, found := c.cache.Get(cacheKey); found {
		return cached.(decimal.Decimal), nil
	}

	rate, err := c.fetchFromAPI(currency, purchaseDate)
	if err != nil {
		return decimal.Zero, err
	}

	c.cache.Set(cacheKey, rate, gocache.DefaultExpiration)
	return rate, nil
}

func (c *TreasuryClient) fetchFromAPI(currency string, purchaseDate time.Time) (decimal.Decimal, error) {
	sixMonthsAgo := purchaseDate.AddDate(0, -6, 0)

	params := url.Values{}
	params.Set("fields", "record_date,currency,exchange_rate")
	params.Set("filter", fmt.Sprintf(
		"currency:eq:%s,record_date:gte:%s,record_date:lte:%s",
		currency,
		sixMonthsAgo.Format(dateLayout),
		purchaseDate.Format(dateLayout),
	))
	params.Set("sort", "-record_date")
	params.Set("page[size]", "10")

	// TODO: Treasury API may return paginated results if many rates exist.
	// page[size]=10 with sort=-record_date is sufficient for our use case,
	// but worth revisiting if unexpected misses occur in production.

	reqURL := fmt.Sprintf("%s?%s", c.baseURL, params.Encode())

	resp, err := c.httpClient.Get(reqURL)
	if err != nil {
		return decimal.Zero, &domain.ExternalServiceError{
			Message: fmt.Sprintf("failed to reach Treasury API: %v", err),
		}
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return decimal.Zero, &domain.ExternalServiceError{
			Message: fmt.Sprintf("Treasury API returned status %d", resp.StatusCode),
		}
	}

	var result treasuryResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return decimal.Zero, &domain.ExternalServiceError{
			Message: fmt.Sprintf("failed to decode Treasury API response: %v", err),
		}
	}

	if len(result.Data) == 0 {
		return decimal.Zero, &domain.ExchangeRateUnavailableError{
			Currency: currency,
			Date:     purchaseDate.Format(dateLayout),
		}
	}

	// Use most recent rate on or before purchase date.
	// API returns sorted by -record_date, but we sort explicitly
	// to not trust external ordering blindly.
	sort.Slice(result.Data, func(i, j int) bool {
		return result.Data[i].RecordDate > result.Data[j].RecordDate
	})

	// decimal.NewFromString eliminates float64 parsing imprecision.
	// "4.9713" parsed as float64 may not round-trip correctly.
	rate, err := decimal.NewFromString(result.Data[0].ExchangeRate)
	if err != nil {
		return decimal.Zero, &domain.ExternalServiceError{
			Message: fmt.Sprintf("invalid exchange rate value: %s", result.Data[0].ExchangeRate),
		}
	}

	return rate, nil
}
