# Implementation Notes

## Config

```go
type Config struct {
    AccountID  string
    DatabaseID string
    APIToken   string
    BaseURL    string
    HTTPClient *http.Client
    UserAgent  string
    Retry      RetryConfig
}
```

Validation:

- `AccountID` is required for all account-scoped D1 APIs.
- `APIToken` is required unless the caller injects a custom transport that handles auth.
- `DatabaseID` is optional at client construction, but required by query helpers unless using `*In` methods.

## Request Layer

One internal method should own HTTP behavior:

```go
func (c *Client) do(ctx context.Context, method, path string, query url.Values, body any, out any) error
```

Responsibilities:

- JSON encode request body.
- Add `Authorization: Bearer`.
- Add `Content-Type: application/json`.
- Decode Cloudflare envelope.
- Return structured errors.
- Retry retryable statuses.

## Errors

Expose rich errors:

```go
type APIError struct {
    StatusCode int
    Errors []ResponseInfo
    Messages []ResponseInfo
    Body string
}
```

Helpers:

```go
func IsRateLimited(err error) bool
func IsNotFound(err error) bool
func IsRetryable(err error) bool
```

## Types

Use flexible numeric fields where Cloudflare documents float-ish numbers, but provide helpers to get `int64` safely.

Rows should preserve JSON values:

```go
type RawResult struct {
    Meta QueryMeta
    Results RawRows
    Success bool
}

type RawRows struct {
    Columns []string
    Rows [][]any
}
```

## Friendly Helpers

Helpers should not hide metadata:

```go
func (r RawResult) First() []any
func (r RawResult) Maps() []map[string]any
func (r RawResult) RowsRead() int64
func (r RawResult) RowsWritten() int64
```

## Testing

Use `httptest.Server`.

Required tests:

- auth header is sent
- base URL override works
- raw request body shape is correct
- query request body shape is correct
- API errors become `APIError`
- retry runs on `429` and `500`
- no retry on `400`
- import upload uses presigned URL without Cloudflare auth header
- batch helpers send multiple statements as semicolon-joined SQL

