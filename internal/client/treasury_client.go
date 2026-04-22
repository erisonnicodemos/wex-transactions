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

// TreasuryClient fetches exchange rates from the US Treasury Fiscal Data API.
// Rates are cached in memory — Treasury publishes quarterly and rates never change
// after publication, so there's no point hitting the API twice for the same lookup.
type TreasuryClient struct {
	httpClient *http.Client
	baseURL    string
	cache      *gocache.Cache
}

func NewTreasuryClient(baseURL string, timeout time.Duration) *TreasuryClient {
	return &TreasuryClient{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    baseURL,
		cache:      gocache.New(24*time.Hour, 1*time.Hour),
	}
}

func (c *TreasuryClient) FetchExchangeRate(currency string, purchaseDate time.Time) (decimal.Decimal, error) {
	key := fmt.Sprintf("%s_%s", currency, purchaseDate.Format(dateLayout))

	if hit, found := c.cache.Get(key); found {
		return hit.(decimal.Decimal), nil
	}

	rate, err := c.fetchFromAPI(currency, purchaseDate)
	if err != nil {
		return decimal.Zero, err
	}

	c.cache.Set(key, rate, gocache.DefaultExpiration)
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

	// TODO: if a currency has many historical records this might need pagination.
	// page[size]=10 handles our case fine for now.

	resp, err := c.httpClient.Get(fmt.Sprintf("%s?%s", c.baseURL, params.Encode()))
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

	// API returns sorted by -record_date already, but let's not rely on that.
	sort.Slice(result.Data, func(i, j int) bool {
		return result.Data[i].RecordDate > result.Data[j].RecordDate
	})

	// Parse as decimal directly — float64 would lose precision on values like "4.9713"
	rate, err := decimal.NewFromString(result.Data[0].ExchangeRate)
	if err != nil {
		return decimal.Zero, &domain.ExternalServiceError{
			Message: fmt.Sprintf("invalid exchange rate value: %s", result.Data[0].ExchangeRate),
		}
	}

	return rate, nil
}
