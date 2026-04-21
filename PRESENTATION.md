# WEX — Technical Interview Presentation
### Teleprompter — Erison Nicodemos

---

> **How to use this file:**
> Read naturally. Pause between sections. Don't rush.
> The goal is to sound like someone who built this — not someone who memorized a script.

---

## Opening — 30 seconds

"Thanks for the opportunity to walk you through what I built.

I want to be upfront: I treated this assessment as if it were going to production. Not because I was trying to impress — but because that's how I work. Every decision I made, I made it thinking about the engineer who would maintain this after me."

---

## The Problem — 1 minute

"The challenge was straightforward on the surface: store a purchase transaction in USD, and retrieve it converted to a target currency using the US Treasury exchange rate.

Two endpoints. But the devil is in the details.

The Treasury API returns rates quarterly. The requirement says 'within the last 6 months.' Exchange rates are immutable once published. Purchase amounts are financial data. These details are exactly where production systems break if you're not paying attention.

So before I wrote a single line of code, I asked three questions to the recruiting team:
- What's the exact date format expected?
- Is '6 months' calendar months or 180 days?
- When multiple rates exist in the window, which one do we use?

Asking those questions was a deliberate choice. A lead doesn't guess on financial business rules."

---

## Language Choice — 30 seconds

"I built this in Go.

I have 14 years of experience, and my strongest stack is Java and C# — I work with Java 17 and Spring Boot daily at Bradesco. But the brief explicitly mentions Go as a valid option, and I chose it for concrete reasons: single binary, no JVM, Docker image around 5MB, and Go's type system makes error handling explicit in a way that's actually safer for financial code.

I'm not trying to show off. I'm showing that I can evaluate trade-offs and make a reasoned call."

---

## Architecture — 2 minutes

"Let me walk you through the structure.

I used a layered architecture — not Hexagonal, not CQRS. Deliberately. The system has two use cases and one entity. Hexagonal would have been overengineering, and I documented exactly why in the ADR file.

The most important decision was the `domain` package. It has zero external dependencies — no Gin, no GORM, no HTTP. The `Transaction` entity validates itself. `NewTransaction` returns an error if the input is invalid. This means I can test every business rule with plain Go — no mocks, no framework, no setup.

The service layer depends on two interfaces: `TransactionRepository` and `ExchangeRateProvider`. Not on SQLite. Not on the Treasury API. On interfaces. So when someone asks 'can we swap SQLite for PostgreSQL?' — the answer is: change a dependency and four config lines. The service doesn't change.

And there's one decision that's subtle but important: the retrieve operation has no `@Transactional` wrapper. I removed it intentionally. If I wrapped the DB read and the Treasury HTTP call in the same transaction, I'd hold a connection open for up to 10 seconds every time Treasury is slow. Under load, that exhausts the connection pool and takes down the whole application. I documented this in the code with a comment, and in the ADRs."

---

## Financial Precision — 1 minute

"I used `shopspring/decimal` for all monetary values. Not `float64`.

This is non-negotiable in a payments context. `float64` has binary representation issues — `1000.00 * 4.9713` in float64 produces `4971.299999999999`. That's not acceptable when you're converting currencies for a client.

`decimal.Decimal` gives exact arithmetic. The exchange rate comes from the Treasury API as a string — I parse it directly into `decimal.Decimal`, never touching float64. And the `PurchaseAmount` is stored in SQLite as a string column for the same reason — to preserve precision through the database round-trip.

I have a test that explicitly documents this:
`TestTransaction_Convert_DecimalPrecisionOverFloat64` — it proves the decimal result is `4971.30`, not `4971.299999999999`."

---

## Key Technical Decisions — 2 minutes

"A few other things worth calling out:

**Caching.** The Treasury API publishes rates quarterly. Once published, a rate never changes. So I cache by `currency + purchaseDate`. I used `go-cache` — in-memory, no Redis dependency, aligns with the brief's constraint of no external infrastructure. The `@Cacheable` equivalent in Go. If we need distributed cache tomorrow, I introduce a `Cache` interface and swap the implementation. The client doesn't change.

**Error handling.** Go errors are values, and I used typed errors across the domain: `NotFoundError`, `ExchangeRateUnavailableError`, `ExternalServiceError`. The HTTP handler uses `errors.As()` to map them to the right status codes — 404, 422, 503. One place in the entire codebase that knows about both domain errors and HTTP. Clean separation.

**API versioning.** `/api/v1/transactions` from day one. I learned from a previous assessment where the feedback mentioned 'no versioning means future changes break clients.' I didn't wait to be told twice.

**Configuration.** Everything via environment variables. `PORT`, `TREASURY_BASE_URL`, `TREASURY_TIMEOUT_SECONDS`, `DB_PATH`. Nothing hardcoded. Again — learned from real feedback.

**Docker.** Multi-stage build. Final image is `distroless/static` — about 5MB, no shell, no package manager, minimal attack surface. Runs as a non-root user. `CGO_ENABLED=0` because I'm using `modernc.org/sqlite`, a pure-Go driver — no GCC dependency."

---

## Testing — 1 minute

"I have four layers of tests.

Domain tests — pure Go, no setup, test every validation rule including the decimal precision behavior.

Service tests — mock the repository and the exchange rate provider via interfaces. The service doesn't know what SQLite or Treasury is.

Client tests — use `net/http/httptest` to spin up a real HTTP server in the test. I'm testing URL building, JSON parsing, rate selection, and cache behavior. This is the Go equivalent of WireMock — built into the standard library.

Repository tests — use a real SQLite in-memory database. Not a mock. This catches things like timezone loss on TransactionDate or precision loss on PurchaseAmount through a DB round-trip. Mocks would silently swallow those bugs.

All tests run with the race detector: `go test ./... -race`."

---

## ADR — 30 seconds

"I included an Architecture Decision Record — `docs/ADR.md` — with 10 decisions documented.

Each one has: context, decision, alternatives I considered, and consequences.

Things like why I chose Go over Java, why I used layered architecture over Hexagonal, why I removed the DB transaction from the retrieve operation, why I used decimal over float64.

I did this because a lead's job isn't just to write code. It's to communicate decisions to the team so the next engineer understands the reasoning, not just the result."

---

## Closing — 30 seconds

"The project runs with one command: `./setup.sh`.
It checks Go version, downloads dependencies, runs tests, builds, and starts the server.

There's also a Postman collection with 16 requests — happy path, all validation errors, business rule errors, and automated assertions on every request.

I'm happy to go deeper on any of these decisions — the financial precision choice, the error handling strategy, the cache design, anything. These weren't accidental choices."

---

## Quick Answers — If Asked

**"Why Go and not Java?"**
"The brief allows Go. I chose it for concrete reasons: single binary, no JVM overhead, 5MB Docker image, and explicit error handling that's safer for financial code. My daily stack is Java — I'm not avoiding it, I'm making a trade-off call."

**"Why not Hexagonal Architecture?"**
"Two use cases, one entity, one external dependency. Hexagonal solves a problem I don't have here. I documented this in ADR-006. If the system grows to multiple bounded contexts and multiple adapters, I'd revisit."

**"Why SQLite?"**
"The brief says no external databases. SQLite satisfies that while giving me full SQL and GORM support. The migration path to PostgreSQL is documented: change one dependency and four config lines. Zero service code changes."

**"What would you improve with more time?"**
"Two things. First, a proper database migration tool — Flyway equivalent in Go would be `golang-migrate`. Right now I use AutoMigrate which is fine for assessment but not for production. Second, structured logging with correlation IDs — right now it's `log.Printf`, which makes distributed tracing impossible."

---

*— Erison Nicodemos | erisonnicodemos@gmail.com | linkedin.com/in/erisonnicodemos*
