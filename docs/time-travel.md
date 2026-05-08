# Time Travel

Get bookmark:

```go
bookmark, err := client.GetBookmark(ctx, "")
```

Restore by bookmark:

```go
res, err := client.Restore(ctx, "", d1http.RestoreRequest{
    Bookmark: bookmark.Bookmark,
})
```

Restore by timestamp:

```go
ts := time.Now().Add(-1 * time.Hour)
res, err := client.Restore(ctx, "", d1http.RestoreRequest{
    Timestamp: &ts,
})
```

