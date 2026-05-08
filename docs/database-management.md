# Database Management

List:

```go
page, err := client.ListDatabases(ctx, d1http.ListDatabasesOptions{
    Page: 1,
    PerPage: 50,
})
```

Create:

```go
db, err := client.CreateDatabase(ctx, d1http.CreateDatabaseRequest{
    Name: "my-db",
})
```

Get:

```go
db, err := client.GetDatabase(ctx, "database-id")
```

Update/Patch:

```go
db, err := client.PatchDatabase(ctx, "database-id", d1http.PatchDatabaseRequest{
    Name: "new-name",
})
```

Delete:

```go
err := client.DeleteDatabase(ctx, "database-id")
```

