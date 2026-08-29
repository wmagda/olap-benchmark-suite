# OLAP Benchmark Suite — Project Write-up

## Objective

Build a Go-based benchmark to compare **PostgreSQL** (row-oriented storage with indexing) vs **DuckDB** (columnar storage) on the same dataset and query workloads. The goal was to measure both **data load time** and **API query latency** for:

1. An aggregate OLAP-style query — average failure rate grouped by drive model
2. A regular filtered read — list drive stats rows by model

This follows the Backblaze hard drive stats benchmarking scenario: load daily CSV snapshots into SQL, expose a REST API, and tune for query performance.

## Data

- **Source:** [Backblaze Hard Drive Test Data](https://www.backblaze.com/cloud-storage/resources/hard-drive-test-data)
- **Period loaded:** 2020 Q2–Q3 (April–September 2020)
- **Files:** 183 daily CSV files (~10 GB total) in `./data/`
- **Schema:** 131 columns per the 2020 Q2/Q3 layout in `Drive_Stats_Schema_2018_Onward.csv` — core fields (`date`, `serial_number`, `model`, `capacity_bytes`, `failure`) plus ~125 SMART attribute pairs

## What Was Built

### Four Go binaries

| Binary | Role |
|--------|------|
| `cmd/load-postgres` | Standalone CLI — bulk-load CSVs into PostgreSQL, prints ingest timing JSON |
| `cmd/load-duckdb` | Standalone CLI — bulk-load CSVs into DuckDB, prints ingest timing JSON |
| `cmd/postgres` | HTTP API server on `:8080` |
| `cmd/duckdb` | HTTP API server on `:8081` |

Loaders are **not** HTTP endpoints — data is loaded separately before starting the API servers.

### Shared internals

All database access goes through `database/sql` with shared code in `internal/`:

- `schema` — table DDL, column definitions, Postgres indexes
- `store` — insert, list, get-by-id, failure-rate aggregate
- `api` — REST handlers; every response includes `query_time_ms`
- `loader` — CSV discovery and dialect-specific bulk load

### PostgreSQL setup

- Postgres 16 via Docker Compose
- CSV directory mounted read-only at `/data` inside the container
- **Bulk load:** server-side `COPY FROM '/data/…'` (Postgres reads files directly — no Go CSV parsing)
- **Indexes:**
  - Composite `(model, failure)` for the benchmark aggregate query
  - Additional indexes on `model`, `date`, `serial_number`
  - Unique constraint on `(date, serial_number)`

### DuckDB setup

- Embedded database file (`benchmark.duckdb`)
- **Bulk load:** `INSERT … SELECT … FROM read_csv(...)` per file
- Columnar storage; no explicit indexes (relies on columnar scans)

### REST API

Both servers expose the same routes:

| Method | Path | Purpose |
|--------|------|---------|
| `GET` | `/api/stats/failure-rates-by-model` | `AVG(failure)` grouped by `model` |
| `GET` | `/api/records` | Filtered list (`model`, `date`, etc.) |
| `GET` | `/api/records/{id}` | Single row by surrogate ID |
| `POST` | `/api/records` | Insert one record |

## Benchmark Methodology

`scripts/benchmark.sh` runs **10 requests** per query type per backend and reports min, max, avg, median, p95, stdev, and raw samples. Timing uses the `query_time_ms` field returned by the API (database query time measured server-side, excluding JSON serialization).

**Queries tested:**

- **Aggregate:** `GET /api/stats/failure-rates-by-model`
- **Regular:** `GET /api/records?model=ST4000DM000&limit=100`

## Results (full dataset loaded)

After loading all 183 CSV files (~24M+ rows, 49 distinct models in aggregate output):

| Query | PostgreSQL (avg) | DuckDB (avg) | Winner |
|-------|------------------|--------------|--------|
| Failure rate by model | ~9.3 s | ~71 ms | **DuckDB (~130× faster)** |
| List by model (100 rows) | ~3 ms | ~706 ms | **PostgreSQL (~230× faster)** |

Representative run from `./scripts/benchmark.sh`:

```
PostgreSQL — failure rates:  avg 9326 ms  (min 8605, max 11257)
PostgreSQL — list query:      avg    3 ms  (min    1, max    11)

DuckDB     — failure rates:  avg   71 ms  (min   68, max    77)
DuckDB     — list query:      avg  706 ms  (min  609, max   977)
```

### Interpretation

- **Aggregate over many rows:** DuckDB's columnar engine scans only the columns needed (`model`, `failure`) efficiently. PostgreSQL must scan a wide ~10 GB heap row and aggregate despite the composite index — the table width (131 columns) hurts row-store performance on full-table aggregates.

- **Indexed point/range lookup:** PostgreSQL's B-tree index on `model` makes filtered list queries nearly instant. DuckDB pays a higher cost for row-oriented retrieval of 100 wide records.

This is a classic **OLAP vs OLTP trade-off**: columnar wins on analytics; row store + indexes wins on selective reads.

## Load Performance Notes

Initial Postgres loading was slow and disk-heavy because:

1. Go was parsing every CSV row before `COPY` — replaced with server-side `COPY FROM` (~3 s per ~132k-row file vs much slower client-side parsing)
2. Indexes are maintained during insert (~10 GB heap + ~2 GB indexes + WAL)
3. Docker Desktop disk limits can be exhausted on a full load

DuckDB ingest via `read_csv()` is fast and produces a more compact on-disk representation for this workload.

## How to Reproduce

```bash
docker compose up -d --force-recreate

go run ./cmd/load-postgres --fresh
go run ./cmd/load-duckdb --fresh

go run ./cmd/postgres   # :8080
go run ./cmd/duckdb     # :8081

./scripts/benchmark.sh
```

## Possible Next Steps

- Drop indexes before Postgres bulk load, recreate after (faster ingest, less WAL pressure)
- Slim Postgres schema to core columns only if SMART fields aren't needed for benchmarks
- Add materialized view or summary table for failure rates if Postgres aggregate latency matters
- Parameterize benchmark script (iterations, query paths, output format)

## Repository

Code pushed to: https://github.com/wmagda/olap-benchmark-suite
