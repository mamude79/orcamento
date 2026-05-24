# Quickstart: Personal Finance API MVP

## Prerequisites

- Go 1.22 or newer. The local planning environment has Go 1.26.3.
- SQLC installed and available on `PATH`.
- SQLite-compatible driver dependency installed through `go mod tidy` during
  implementation.

## Initial Setup

```powershell
go mod init orcamento
go mod tidy
```

Create the SQLite database through the migration command chosen during
implementation. The expected migration inputs live under `migrations/`.

Generate typed query code after `sqlc.yaml` and `queries/` exist:

```powershell
sqlc generate
```

## Run The API Locally

```powershell
$env:HTTP_ADDR=":8080"
$env:SQLITE_DSN=".\\data\\orcamento.db"
go run .\\cmd\\api
```

## Exercise The Contract

Create a credit card entry:

```powershell
Invoke-RestMethod -Method Post -Uri http://localhost:8080/entries -ContentType "application/json" -Body '{
  "amount": "129.90",
  "date": "2026-05-24",
  "description": "Compra no mercado",
  "paymentMethod": "credit_card"
}'
```

List entries by inclusive period:

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/entries?startDate=2026-05-01&endDate=2026-05-31"
```

Retrieve one entry:

```powershell
Invoke-RestMethod -Method Get -Uri "http://localhost:8080/entries/1"
```

## Run Tests

```powershell
go test ./...
```

Expected coverage areas:

- Domain validation for amount, date, description, and payment method.
- HTTP contract tests for `POST /entries`, `GET /entries`, and
  `GET /entries/{id}`.
- Integration tests using an isolated SQLite database.
- Period-filter tests for inclusive start and end dates.

## Configuration

| Variable | Required | Purpose |
|----------|----------|---------|
| `HTTP_ADDR` | no | HTTP listen address. Defaults to `:8080`. |
| `SQLITE_DSN` | yes | SQLite database path or DSN. |
| `LOG_LEVEL` | no | Structured log verbosity. Defaults to `info`. |
