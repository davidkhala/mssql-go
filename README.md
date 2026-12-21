# mssql-go

Common Go helpers for Microsoft SQL Server, built on [`github.com/microsoft/go-mssqldb`](https://github.com/microsoft/go-mssqldb).

```bash
go get github.com/davidkhala/mssql-go
```

## Package `mssql`

| File | Contents |
|---|---|
| `dsn.go` | `ConnConfig`, `ParseConnConfig` (reads `MSSQL_*` env vars), `BuildDSN`, `Open` |
| `env.go` | `ParsePositiveIntEnv`, `ParseNonNegativeIntEnv`, `ParseDurationEnv`, `ParseBoolEnv` |
| `ident.go` | `QuoteIdent`, `UnquoteIdent`, `SplitDotParts`, `FormatIdentPart`, `FormatTableRef`, `ParseTableParts`, `CatalogPrefix` |
| `retry.go` | `RetryConfig`, `ParseRetryConfig`, `RetryConnect` |
| `meta.go` | `ResolveCurrentSchema`, `QueryUserConnectionsLimit`, `ResolveNonLobColumns` |

## Package `secrets`

Subpackage `github.com/davidkhala/mssql-go/secrets` provides credential resolution across different providers (URI schemes).

| File | Contents |
|---|---|
| `provider.go` | `SecretResult`, `SecretProvider` interface, `Manager`, `DefaultManager`, `DetectScheme` |
| `file.go` | `FileProvider` (handles `file://...` URIs and plain file paths for JSON / text secrets) |
| `env.go` | `EnvProvider` (handles `env://...` URIs for environment variables) |

## Connection environment variables

| Variable | Default | Description |
|---|---|---|
| `MSSQL_DSN` | _(empty)_ | Full `sqlserver://...` URL or ADO/ODBC connection string (overrides host/port/user/password). |
| `MSSQL_HOST` | `localhost` | SQL Server hostname or IP. |
| `MSSQL_PORT` | `1433` (omitted if `MSSQL_INSTANCE` is set) | TCP port (`1..65535`). |
| `MSSQL_INSTANCE` | _(empty)_ | Named instance (e.g. `SQLEXPRESS`). |
| `MSSQL_USER` | _(required unless `MSSQL_DSN`)_ | Login username. |
| `MSSQL_PASSWORD` | _(required unless `MSSQL_DSN`)_ | Login password. |
| `MSSQL_DATABASE` | _(empty)_ | Target database name. |
| `MSSQL_READONLY` | `false` | Sets `applicationintent=ReadOnly`. |
| `MSSQL_PACKET_SIZE` | `16383` | TDS packet size (`512..32767`). `TrustServerCertificate=true` is enabled by default, and SQL Server TLS caps packet size at `16383`. |
| `MSSQL_CONNECT_TIMEOUT` | `15s` | Per-attempt timeout used by `RetryConnect`. |
| `MSSQL_CONNECT_RETRIES` | `12` | Retries after an initial connection failure. |
| `MSSQL_CONNECT_RETRY_INTERVAL` | `10s` | Wait between retries. |

## Example

```go
cfg, err := mssql.ParseConnConfig(os.Getenv)
db, err := mssql.Open(cfg)

retryCfg, err := mssql.ParseRetryConfig(os.Getenv)
err = mssql.RetryConnect(ctx, retryCfg, db.PingContext, nil)
```

## Test

```bash
go test ./...
```
