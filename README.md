<div align="center">

# WEX Purchase Transaction API

**REST API** that stores purchase transactions in USD and retrieves them converted to any currency supported by the [US Treasury Fiscal Data — Rates of Exchange API](https://fiscaldata.treasury.gov/datasets/treasury-reporting-rates-exchange/treasury-reporting-rates-of-exchange).

Built with **Go 1.22** · **Gin** · **SQLite (pure Go)** · **shopspring/decimal**

</div>

---

## Quickstart

```bash
git clone https://github.com/erisonnicodemos/wex-transactions.git
cd wex-transactions
./setup.sh
```

The script does everything: checks Go version → downloads dependencies → runs tests → builds → starts the server.

> **Requires:** Go 1.22+. No GCC, no Docker, no database installation needed.

Once running:

| | URL |
|---|---|
| **Swagger UI** | http://localhost:8080/swagger/index.html |
| **Health** | http://localhost:8080/health |
| **OpenAPI JSON** | http://localhost:8080/swagger/doc.json |

---

## Postman Collection

Import `wex-transactions.postman_collection.json` into Postman to test all endpoints interactively.

The collection includes **16 requests** across 4 folders:

- ✅ Health check
- ✅ Happy path — store + retrieve in multiple currencies
- ✅ Validation errors (400) — all edge cases covered
- ✅ Business rule errors (404, 422)
- ✅ Automated test assertions on every request

> The transaction ID from the store request is automatically saved as a collection variable and reused in all subsequent retrieve requests.

---

## Running Tests

```bash
make test
# or: go test ./... -v -race
```

Tests use Go's built-in `net/http/httptest` to stub the Treasury API — no WireMock, no external dependencies.

Test coverage:
- `domain/` — business rules and decimal precision
- `service/` — use case orchestration with mocks
- `client/` — Treasury API HTTP client including cache behavior
- `repository/` — SQLite round-trip including decimal and date preservation
- `test/` — full HTTP integration tests

---

## Make Targets

```bash
make setup        # one-command: tidy + test + build + run
make run          # start the application
make test         # run all tests with race detector
make build        # compile binary to bin/
make swagger      # regenerate Swagger docs
make docker-build # build Docker image
make docker-run   # run Docker container
make tidy         # go mod tidy + verify
make lint         # go vet
```

---

## Docker

```bash
docker build -t wex-transactions .
docker run -p 8080:8080 wex-transactions
```

Multi-stage build — final image uses `distroless/static` (~5MB). Runs as non-root user.

---

## Configuration

All configuration via environment variables. No hardcoded values in application code.

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `TREASURY_BASE_URL` | Treasury Fiscal Data URL | Exchange rate API base URL (overridable in tests) |
| `TREASURY_TIMEOUT_SECONDS` | `10` | HTTP timeout for Treasury API calls (seconds) |
| `DB_PATH` | `:memory:` | SQLite path — `:memory:` means in-memory, no file created |

---

## API Reference

### POST `/api/v1/transactions` — Store a Purchase Transaction

**Request:**
```json
{
  "description": "Office supplies",
  "transactionDate": "2024-03-10",
  "purchaseAmount": 123.45
}
```

| Field | Type | Rules |
|---|---|---|
| `description` | string | Required · max 50 characters |
| `transactionDate` | string | Required · ISO 8601 (`yyyy-MM-dd`) |
| `purchaseAmount` | decimal | Required · positive · max 2 decimal places |

**Response `201 Created`:**
```json
{
  "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "description": "Office supplies",
  "transactionDate": "2024-03-10T00:00:00Z",
  "purchaseAmountUsd": "123.45"
}
```

---

### GET `/api/v1/transactions/{id}?currency={currency}` — Retrieve with Conversion

| Parameter | Description | Example |
|---|---|---|
| `id` | Transaction UUID | `3fa85f64-5717-4562-b3fc-2c963f66afa6` |
| `currency` | Currency label from Treasury API | `Brazil-Real` |

The exchange rate used is the most recent rate **on or before** the transaction date, within a **6-month lookback window**.

**Response `200 OK`:**
```json
{
  "id": "3fa85f64-5717-4562-b3fc-2c963f66afa6",
  "description": "Office supplies",
  "transactionDate": "2024-03-10T00:00:00Z",
  "purchaseAmountUsd": "123.45",
  "currency": "Brazil-Real",
  "exchangeRate": "4.97",
  "convertedAmount": "613.55"
}
```

---

### Error Responses

All errors follow [RFC 7807 — Problem Details for HTTP APIs](https://datatracker.ietf.org/doc/html/rfc7807):

```json
{
  "type": "urn:wex:error:exchange-rate-unavailable",
  "title": "Exchange Rate Unavailable",
  "status": 422,
  "detail": "No exchange rate available for currency 'Brazil-Real' within 6 months of 2015-01-01. The purchase cannot be converted to the target currency."
}
```

| Status | When |
|---|---|
| `400 Bad Request` | Validation failure (see `detail` for field-level info) |
| `404 Not Found` | Transaction ID does not exist |
| `422 Unprocessable Entity` | No exchange rate available within 6 months of the purchase date |
| `503 Service Unavailable` | Treasury API temporarily unreachable |

---

## Project Structure

```
wex-transactions/
├── cmd/api/                    → entry point, dependency wiring
├── internal/
│   ├── domain/                 → Transaction entity, typed errors, interfaces
│   │                             (zero external dependencies — pure Go)
│   ├── service/                → business logic (depends only on domain interfaces)
│   ├── handler/                → HTTP layer (Gin) + RFC 7807 error mapping
│   ├── repository/             → SQLite/GORM persistence
│   ├── client/                 → Treasury API HTTP client + in-memory cache
│   └── config/                 → environment-based configuration
├── docs/                       → Swagger stub + Architecture Decision Records
├── test/                       → HTTP integration tests
├── setup.sh                    → one-command setup script
├── Makefile                    → development targets
├── Dockerfile                  → multi-stage, distroless, non-root
└── wex-transactions.postman_collection.json
```

---

## Architecture Decisions

Key decisions — context, alternatives considered, and consequences — are documented in [`docs/ADR.md`](docs/ADR.md).

Highlights:

- **`shopspring/decimal` over `float64`** — financial arithmetic requires exact decimal representation. `float64` causes precision loss (e.g. `1000.00 * 4.9713 = 4971.299999999999`).
- **Domain package with zero external dependencies** — `Transaction`, typed errors, and interfaces have no Gin, GORM, or HTTP imports. Fully testable with plain Go.
- **No DB transaction wrapping external HTTP calls** — keeping a connection open during a Treasury API call (up to 10s) exhausts the connection pool under load.
- **`modernc.org/sqlite`** — pure-Go SQLite driver. No CGO, no GCC required. `CGO_ENABLED=0` build.
- **Configuration via env vars** — no hardcoded values. Different environments require only different env vars, not code changes.

---

## Currency Labels

Currency labels follow the Treasury API format. Some common examples:

| Country | Label |
|---|---|
| Brazil | `Brazil-Real` |
| Canada | `Canada-Dollar` |
| Euro Zone | `Euro Zone-Euro` |
| Japan | `Japan-Yen` |
| United Kingdom | `United Kingdom-Pound` |
| Mexico | `Mexico-Peso` |

Full list: [Treasury Rates of Exchange](https://fiscaldata.treasury.gov/datasets/treasury-reporting-rates-exchange/treasury-reporting-rates-of-exchange)

