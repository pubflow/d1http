# API Coverage

The package should cover the following Cloudflare D1 endpoints.

## Database Management

| Method | Endpoint | Client method |
|---|---|---|
| `GET` | `/accounts/{account_id}/d1/database` | `ListDatabases` |
| `GET` | `/accounts/{account_id}/d1/database/{database_id}` | `GetDatabase` |
| `POST` | `/accounts/{account_id}/d1/database` | `CreateDatabase` |
| `PUT` | `/accounts/{account_id}/d1/database/{database_id}` | `UpdateDatabase` |
| `PATCH` | `/accounts/{account_id}/d1/database/{database_id}` | `PatchDatabase` |
| `DELETE` | `/accounts/{account_id}/d1/database/{database_id}` | `DeleteDatabase` |

## Querying

| Method | Endpoint | Client method |
|---|---|---|
| `POST` | `/accounts/{account_id}/d1/database/{database_id}/raw` | `Raw`, `RawIn`, `BatchRaw` |
| `POST` | `/accounts/{account_id}/d1/database/{database_id}/query` | `Query`, `QueryIn`, `BatchQuery` |

`/raw` returns rows as arrays and is best for high-performance code. `/query` returns object-shaped rows and is friendlier for debugging/admin tools.

## Import / Export

| Method | Endpoint | Client method |
|---|---|---|
| `POST` | `/accounts/{account_id}/d1/database/{database_id}/export` | `Export`, `PollExport`, `ExportUntilComplete` |
| `POST` | `/accounts/{account_id}/d1/database/{database_id}/import` | `InitImport`, `IngestImport`, `PollImport`, `ImportSQL` |
| `PUT` | presigned upload URL | `UploadImportSQL` |

Import is multi-step:

1. Calculate MD5 etag of SQL file.
2. `InitImport` with action `init`.
3. Upload file bytes to the returned `upload_url`.
4. `IngestImport` with action `ingest`.
5. Poll until complete or error.

## Time Travel

| Method | Endpoint | Client method |
|---|---|---|
| `GET` | `/accounts/{account_id}/d1/database/{database_id}/time_travel/bookmark` | `GetBookmark` |
| `POST` | `/accounts/{account_id}/d1/database/{database_id}/time_travel/restore` | `Restore` |

The restore request should support both bookmark and timestamp style parameters if Cloudflare accepts them.

## Token Verification

| Method | Endpoint | Client method |
|---|---|---|
| `GET` | `/accounts/{account_id}/tokens/verify` | `VerifyAccountToken` |
| `GET` | `/user/tokens/verify` | `VerifyUserToken` |

Both methods are useful because Cloudflare has user-level and account-level token verification paths. The forked D1 drivers only changed one of these; `d1http` should expose both explicitly.

