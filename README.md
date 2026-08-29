# OLAP Benchmark Suite

Go benchmark suite for comparing PostgreSQL (row store + composite index) vs DuckDB (columnar storage) on Backblaze hard drive stats data.

## Prerequisites

- Go 1.22+
- Docker (for PostgreSQL)
- CSV data in `./data/` (2020 Q2–Q3 daily files from [Backblaze Hard Drive Test Data](https://www.backblaze.com/cloud-storage/resources/hard-drive-test-data))

## Quick Start

```bash
# Start PostgreSQL
docker compose up -d

# Load data (standalone CLIs — prints ingest timing as JSON)
go run ./cmd/load-postgres --fresh
go run ./cmd/load-duckdb --fresh

# Start API servers
go run ./cmd/postgres   # http://localhost:8080
go run ./cmd/duckdb     # http://localhost:8081
```

## Loaders

Standalone CLIs that bulk-load all CSV files from `data/` and print timing to stdout:

```bash
go run ./cmd/load-postgres [--fresh] [--data-dir ./data]
go run ./cmd/load-duckdb   [--fresh] [--data-dir ./data]
```

| Flag / env | Default | Description |
|------------|---------|-------------|
| `--data-dir` / `DATA_DIR` | `./data` | Host directory used to discover CSV files |
| `--postgres-data-dir` / `POSTGRES_DATA_DIR` | `/data` | Path to the same CSV files as seen by Postgres (Docker mount) |
| `--fresh` | `false` | Postgres: truncate table. DuckDB: delete and recreate DB file |
| `DATABASE_URL` | `postgres://benchmark:benchmark@localhost:5432/backblaze?sslmode=disable` | Postgres connection |
| `DUCKDB_PATH` | `./benchmark.duckdb` | DuckDB database file |

Example output:

```json
{
  "total_ms": 123456,
  "files_loaded": 183,
  "rows_loaded": 24000000,
  "per_file": [{ "file": "2020-04-01.csv", "rows": 132000, "duration_ms": 890 }]
}
```

## REST API

Both servers expose the same endpoints. All responses include `query_time_ms` for benchmark comparison.

| Method | Path | Description |
|--------|------|-------------|
| `POST` | `/api/records` | Insert a single drive stats record |
| `GET` | `/api/records` | List records (`model`, `serial_number`, `date`, `date_from`, `date_to`, `limit`, `offset`) |
| `GET` | `/api/records/{id}` | Get record by ID |
| `GET` | `/api/stats/failure-rates-by-model` | Average failure rate grouped by model |

### Examples

```bash
# Benchmark aggregate query (Postgres vs DuckDB)
curl http://localhost:8080/api/stats/failure-rates-by-model
curl http://localhost:8081/api/stats/failure-rates-by-model

# Filtered list query
curl "http://localhost:8080/api/records?model=ST4000DM000&limit=10"

# Insert a record
curl -X POST http://localhost:8080/api/records \
  -H 'Content-Type: application/json' \
  -d '{"date":"2020-04-02","serial_number":"TEST123","model":"ST4000DM000","capacity_bytes":4000787030016,"failure":0}'
```

## Architecture

- **PostgreSQL**: server-side `COPY FROM` bulk load (CSV mounted at `/data` in Docker), composite index on `(model, failure)` for the aggregate query
- **DuckDB**: `read_csv()` bulk load, columnar scan for aggregates
- Shared `database/sql` repository and HTTP handlers in `internal/`

## Configuration

| App | Env | Default |
|-----|-----|---------|
| Postgres API | `PORT` | `8080` |
| DuckDB API | `PORT` | `8081` |
| Postgres API / loader | `DATABASE_URL` | see above |
| DuckDB API / loader | `DUCKDB_PATH` | `./benchmark.duckdb` |


# Results
OLAP Benchmark Suite — query timing (10 requests each)


========================================
PostgreSQL (http://localhost:8080)
========================================
Running 10 failure-rate requests...
Failure rates by model (/api/stats/failure-rates-by-model)
  requests:  10
  min:       8605.00 ms
  max:       11257.00 ms
  avg:       9326.60 ms
  median:    9191.50 ms
  p95:       10663.45 ms
  stdev:     802.74 ms
  samples:   9248, 9135, 9938, 8712, 8702, 8769, 9565, 11257, 9335, 8605

Running 10 list query requests...
List records (/api/records?model=ST4000DM000&limit=100)
  requests:  10
  min:       1.00 ms
  max:       11.00 ms
  avg:       3.10 ms
  median:    2.00 ms
  p95:       7.85 ms
  stdev:     3.00 ms
  samples:   11, 2, 1, 1, 1, 2, 2, 3, 4, 4

========================================
DuckDB (http://localhost:8081)
========================================
Running 10 failure-rate requests...
Failure rates by model (/api/stats/failure-rates-by-model)
  requests:  10
  min:       68.00 ms
  max:       77.00 ms
  avg:       71.40 ms
  median:    71.00 ms
  p95:       75.20 ms
  stdev:     2.46 ms
  samples:   77, 73, 70, 69, 68, 72, 71, 71, 72, 71

Running 10 list query requests...
List records (/api/records?model=ST4000DM000&limit=100)
  requests:  10
  min:       609.00 ms
  max:       977.00 ms
  avg:       706.30 ms
  median:    681.50 ms
  p95:       877.10 ms
  stdev:     104.57 ms
  samples:   977, 694, 669, 609, 627, 721, 755, 698, 667, 646