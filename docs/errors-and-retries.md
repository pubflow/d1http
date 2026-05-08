# Errors and Retries

Cloudflare errors are returned as `*d1http.APIError`.

```go
_, err := client.Raw(ctx, "INVALID SQL")
var apiErr *d1http.APIError
if errors.As(err, &apiErr) {
    fmt.Println(apiErr.StatusCode)
    fmt.Println(apiErr.Errors)
}
```

Helpers:

```go
d1http.IsRateLimited(err)
d1http.IsNotFound(err)
d1http.IsRetryable(err)
```

Retries are applied to:

- `429`
- `5xx`

Configure:

```go
client := d1http.New(d1http.Config{
    AccountID: "...",
    APIToken: "...",
    Retry: d1http.RetryConfig{
        MaxRetries: 3,
    },
})
```

