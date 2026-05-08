# Redge Integration

`d1http` is generic. Redge should build its own D1 backend on top:

```text
d1http
  -> generic Cloudflare D1 HTTP API client

redge/internal/backend/d1
  -> Redis-compatible Store implementation using d1http
```

Recommended Redge env:

```env
DATABASE_URL=d1://account_id/database_id
D1_API_TOKEN=...
```

Redge should parse `DATABASE_URL`, build a `d1http.Client`, and implement Redis semantics explicitly:

- `GET`
- `SET`
- `DEL`
- `EXPIRE`
- `TTL`
- `INCRBY`
- hash/set/zset commands later

Do not use GORM for Redge's D1 hot path. Direct D1 HTTP gives better control over batching, metadata, errors, and binary-safe encoding.

