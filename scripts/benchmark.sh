#!/usr/bin/env bash
set -euo pipefail

POSTGRES_URL="${POSTGRES_URL:-http://localhost:8080}"
DUCKDB_URL="${DUCKDB_URL:-http://localhost:8081}"
ITERATIONS="${ITERATIONS:-10}"
LIST_QUERY_PATH="${LIST_QUERY_PATH:-/api/records?model=ST4000DM000&limit=100}"
FAILURE_RATES_PATH="${FAILURE_RATES_PATH:-/api/stats/failure-rates-by-model}"

die() {
  echo "error: $*" >&2
  exit 1
}

require_cmd() {
  command -v "$1" >/dev/null 2>&1 || die "required command not found: $1"
}

check_server() {
  local name=$1
  local base_url=$2
  local attempt
  for attempt in $(seq 1 15); do
    if curl -sf "${base_url}/health" >/dev/null; then
      return 0
    fi
    sleep 1
  done
  die "${name} not reachable at ${base_url} (is the server running?)"
}

fetch_query_time_ms() {
  local url=$1
  local body
  body=$(curl -sf "$url") || return 1
  QUERY_BODY=$body python3 - <<'PY'
import json, os, sys
try:
    data = json.loads(os.environ["QUERY_BODY"])
    print(data["query_time_ms"])
except (KeyError, json.JSONDecodeError, TypeError) as exc:
    print(f"failed to parse query_time_ms: {exc}", file=sys.stderr)
    sys.exit(1)
PY
}

run_series() {
  local url=$1
  local outfile=$2
  local i ms
  : >"$outfile"
  for i in $(seq 1 "$ITERATIONS"); do
    ms=$(fetch_query_time_ms "$url") || return 1
    echo "$ms" >>"$outfile"
  done
}

print_stats() {
  local label=$1
  local times_file=$2
  python3 - "$label" "$times_file" <<'PY'
import statistics
import sys

label = sys.argv[1]
with open(sys.argv[2], encoding="utf-8") as fh:
    values = [float(line.strip()) for line in fh if line.strip()]

values_sorted = sorted(values)
n = len(values)

def percentile(p: float) -> float:
    if n == 1:
        return values_sorted[0]
    k = (n - 1) * p
    f = int(k)
    c = min(f + 1, n - 1)
    if f == c:
        return values_sorted[f]
    return values_sorted[f] + (values_sorted[c] - values_sorted[f]) * (k - f)

stdev = statistics.stdev(values) if n > 1 else 0.0

print(f"{label}")
print(f"  requests:  {n}")
print(f"  min:       {min(values):.2f} ms")
print(f"  max:       {max(values):.2f} ms")
print(f"  avg:       {statistics.mean(values):.2f} ms")
print(f"  median:    {statistics.median(values):.2f} ms")
print(f"  p95:       {percentile(0.95):.2f} ms")
print(f"  stdev:     {stdev:.2f} ms")
print(f"  samples:   {', '.join(str(int(v) if v == int(v) else v) for v in values)}")
print()
PY
}

benchmark_app() {
  local app_name=$1
  local base_url=$2
  local tmpdir
  tmpdir=$(mktemp -d)

  echo "========================================"
  echo "${app_name} (${base_url})"
  echo "========================================"

  echo "Running ${ITERATIONS} failure-rate requests..."
  run_series "${base_url}${FAILURE_RATES_PATH}" "${tmpdir}/failure.txt" \
    || die "${app_name} failure-rate benchmark failed"
  print_stats "Failure rates by model (${FAILURE_RATES_PATH})" "${tmpdir}/failure.txt"

  echo "Running ${ITERATIONS} list query requests..."
  run_series "${base_url}${LIST_QUERY_PATH}" "${tmpdir}/list.txt" \
    || die "${app_name} list query benchmark failed"
  print_stats "List records (${LIST_QUERY_PATH})" "${tmpdir}/list.txt"

  rm -rf "$tmpdir"
}

main() {
  require_cmd curl
  require_cmd python3

  echo "OLAP Benchmark Suite — query timing (${ITERATIONS} requests each)"
  echo

  check_server "Postgres API" "$POSTGRES_URL"
  check_server "DuckDB API" "$DUCKDB_URL"
  echo

  benchmark_app "PostgreSQL" "$POSTGRES_URL"
  benchmark_app "DuckDB" "$DUCKDB_URL"

  echo "Done."
}

main "$@"
