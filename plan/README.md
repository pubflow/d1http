# d1http Plan

`d1http` is a friendly, complete Go client for Cloudflare D1 over the official Cloudflare HTTP API.

It is intentionally **not** a GORM driver and **not** a Redge-specific package. It should be useful for any Go project that wants direct, typed, observable access to D1.

## Goals

- Cover the Cloudflare D1 HTTP API surface:
  - database CRUD
  - `/query`
  - `/raw`
  - export
  - import
  - time travel bookmark and restore
  - token verification helpers
- Make SQL execution ergonomic:
  - `Raw(ctx, sql, params...)`
  - `Query(ctx, sql, params...)`
  - `Exec(ctx, sql, params...)`
  - `BatchRaw(ctx, []Statement)`
- Preserve D1 metadata:
  - rows read
  - rows written
  - duration
  - served-by colo/region
  - database size after query
- Be context-first and production-friendly:
  - no hidden `context.Background()`
  - configurable HTTP client
  - request timeout support through caller context
  - retries for 429/5xx
  - API errors with structured Cloudflare error details
- Be easy to document and test without a real D1 account using `httptest`.

## Non-Goals

- GORM integration in the first package.
- `database/sql` driver in the first package.
- Redge-specific Redis semantics.
- Hiding D1 behavior behind fake local SQLite transactions.

## Planned Files

```text
d1http/
  go.mod
  client.go
  config.go
  request.go
  errors.go
  types.go
  database.go
  query.go
  export.go
  import.go
  timetravel.go
  token.go
  helpers.go
  client_test.go
  query_test.go
  database_test.go
  README.md
  docs/
    quickstart.md
    configuration.md
    querying.md
    database-management.md
    import-export.md
    time-travel.md
    errors-and-retries.md
    redge-integration.md
```

## API Style

```go
client := d1http.New(d1http.Config{
    AccountID:  os.Getenv("CLOUDFLARE_ACCOUNT_ID"),
    DatabaseID: os.Getenv("D1_DATABASE_ID"),
    APIToken:   os.Getenv("CLOUDFLARE_API_TOKEN"),
})

res, err := client.Raw(ctx, "SELECT * FROM users WHERE id = ?", 123)
```

Management APIs accept explicit database IDs when needed:

```go
db, err := client.GetDatabase(ctx, "database-id")
```

If `Config.DatabaseID` is set, query helpers can omit the database ID:

```go
_, err := client.Exec(ctx, "CREATE TABLE IF NOT EXISTS users (id INTEGER PRIMARY KEY)")
```

