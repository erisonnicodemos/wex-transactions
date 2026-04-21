# Architecture Decision Records

This document captures the key architectural decisions made during the development of the WEX Purchase Transaction Service (Go implementation).

---

## ADR-001: Go over Java

**Status:** Accepted

**Context**
The product brief allows Go or Java. The system has two endpoints, one external dependency, and straightforward business logic.

**Decision**
Implement in Go 1.22.

**Reasons**
- Go produces a single statically-linked binary — no JVM, no runtime installation required
- Docker final image is ~20MB vs ~200MB+ with a JRE
- Go's `net/http` and `net/http/httptest` are part of the standard library — no WireMock equivalent needed for tests
- Typed errors (`errors.As`) make error propagation across layers explicit and safe
- Configuration via `os.Getenv` is idiomatic and requires no framework

**Consequences**
- ✅ Simpler deployment — binary + Alpine
- ✅ Faster cold start
- ✅ Smaller attack surface
- ⚠️ CGO required for SQLite — slightly complicates cross-compilation

---

## ADR-002: Domain-Centric Package Structure

**Status:** Accepted

**Context**
Go projects commonly use flat structures or feature-based packages. For a financial API, keeping business rules isolated from infrastructure is critical for testability and long-term maintainability.

**Decision**
Use a layered package structure with `domain` as the center: `domain → service → handler/repository/client`.

**The domain package has zero external dependencies** — no Gin, no GORM, no HTTP. It can be tested with plain Go and no test framework.

**Alternatives Considered**
- **Flat structure** — all files in one package. Simple for tiny projects, but mixes concerns as the codebase grows.
- **Feature packages** — group by feature (e.g., `transactions/`). Works well in larger systems; unnecessary overhead here.

**Consequences**
- ✅ Business logic testable without any infrastructure
- ✅ Clear dependency direction — infrastructure depends on domain, never the reverse
- ✅ Easy to identify where a change belongs

---

## ADR-003: Typed Domain Errors

**Status:** Accepted

**Context**
Error handling in Go is explicit — errors are values. The handler needs to map domain errors to HTTP status codes without coupling the domain to HTTP.

**Decision**
Define typed errors in the `domain` package: `NotFoundError`, `ExchangeRateUnavailableError`, `ExternalServiceError`. The handler uses `errors.As()` to identify and map them.

```go
var notFound *domain.NotFoundError
if errors.As(err, &notFound) {
    c.JSON(http.StatusNotFound, ...)
}
```

**Alternatives Considered**
- **Sentinel errors** (`var ErrNotFound = errors.New(...)`) — simple, but lose structured context (e.g., the missing ID).
- **Error codes/enums** — more complex, no benefit over typed errors for this scale.

**Consequences**
- ✅ Domain errors carry structured context
- ✅ Handler maps errors without string matching or fragile type assertions
- ✅ New error types are automatically unhandled (compile-time-visible gap)

---

## ADR-004: SQLite In-Memory over PostgreSQL

**Status:** Accepted

**Context**
The brief requires no external database installation. The application needs a persistence layer with proper query support.

**Decision**
Use SQLite in-memory via GORM. `DB_PATH=:memory:` means no file is created.

**Production migration path**
Set `DB_PATH` to a PostgreSQL DSN and swap `gorm.io/driver/sqlite` for `gorm.io/driver/postgres`. Zero application code changes — GORM abstracts the driver.

**Consequences**
- ✅ No external infrastructure
- ✅ Full SQL support and GORM compatibility
- ⚠️ Requires CGO — pure Go builds need driver swap
- ⚠️ Data lost on restart — expected for assessment scope

---

## ADR-005: go-cache over Redis

**Status:** Accepted

**Context**
Treasury publishes rates quarterly. Once published, a rate is immutable. Caching avoids redundant external calls.

**Decision**
Use `go-cache` (in-memory, no external dependency). 24h TTL, max 1000 entries.

**Production migration path**
Introduce a `Cache` interface, implement it with Redis. `TreasuryClient` receives the interface — no changes to the client's core logic.

**Consequences**
- ✅ No external infrastructure
- ✅ Zero-latency cache hits
- ⚠️ Cache is local per instance in multi-node deployments — correctness maintained, efficiency reduced

---

## ADR-006: ExchangeRateProvider Interface — Dependency Inversion

**Status:** Accepted

**Context**
`TransactionService` needs exchange rates. Direct dependency on `TreasuryClient` would couple business logic to HTTP infrastructure.

**Decision**
Define `ExchangeRateProvider` interface in the `domain` package. `TreasuryClient` implements it. `TransactionService` depends only on the interface.

**Consequences**
- ✅ Service is decoupled from HTTP and Treasury specifics
- ✅ Tests mock the interface — `TreasuryClient` is invisible to service tests
- ✅ Swapping the rate source requires zero service changes

---

## ADR-007: No Transaction Wrapping Around External HTTP Call

**Status:** Accepted

**Context**
The `Retrieve` operation reads from the DB and calls the Treasury API. Wrapping both in a DB transaction would hold a connection open for the full HTTP timeout duration.

**Decision**
No explicit transaction in `Retrieve`. The repository call uses GORM's default per-operation transaction. The connection is released before `FetchExchangeRate` is called.

**Consequences**
- ✅ DB connection pool not exhausted by slow Treasury responses
- ✅ Simpler code
- ⚠️ Intentional absence documented explicitly in the service comment

---

## ADR-008: API Versioning via URL Path

**Status:** Accepted

**Context**
APIs evolve. Without versioning, breaking changes force all clients to update simultaneously.

**Decision**
Use URL path versioning: `/api/v1/transactions`. Version visible in logs, routing rules, and API gateways.

**Consequences**
- ✅ Breaking changes go under `/api/v2/` — existing consumers unaffected
- ✅ Visible in logs and infrastructure rules
- ⚠️ Clients must update base URL when migrating versions

---

## ADR-009: Configuration via Environment Variables

**Status:** Accepted

**Context**
The previous assessment feedback (Jessica Lansky) cited "no configuration externalization" as a critical gap — connection strings and timeouts hardcoded in application code.

**Decision**
All configuration loaded from environment variables via `os.Getenv` with safe defaults. No hardcoded values in application code.

**Consequences**
- ✅ Different values per environment (dev/staging/prod) without code changes
- ✅ Secrets never committed to source control
- ✅ Docker-friendly — values passed via `-e` flags or orchestrator secrets

---

## ADR-010: net/http/httptest over External Mock Server

**Status:** Accepted

**Context**
The Java version used WireMock to stub the Treasury API in integration tests. Go's standard library provides `net/http/httptest` which serves the same purpose.

**Decision**
Use `net/http/httptest.NewServer` to stub the Treasury API in tests. No external test dependency needed.

**Consequences**
- ✅ No WireMock or equivalent dependency
- ✅ Tests run anywhere Go runs — no Docker, no ports, no setup
- ✅ Full HTTP stack tested — URL building, JSON parsing, status code handling
