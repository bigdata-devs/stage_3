#!/usr/bin/env bash
# End-to-end evidence of the Docker Compose deployment: it builds the four images,
# starts MongoDB, Garage and the three services, submits real books to the shared
# task list from inside the compose network, and proves the two properties of the
# stack — work submitted while a worker is down waits and is done when it returns,
# and named volumes survive recreation.
set -euo pipefail

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

pass() {
  echo "PASS: $*"
}

wait_ready() {
  local url="$1"
  local name="$2"
  for _ in $(seq 1 90); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 2
  done
  docker compose ps >&2
  fail "$name never answered $url"
}

run_control() {
  docker compose --profile tools run --rm --build control "$@"
}

summary_field() {
  local text="$1"
  local field="$2"
  grep -o "${field}=[0-9]*" <<<"$text" | tail -1 | cut -d= -f2
}

echo "== building images and starting the stack =="
docker compose --profile tools down -v --remove-orphans >/dev/null 2>&1 || true
docker compose up -d --build
wait_ready "http://localhost:7001/ingest/list" "ingestion"
wait_ready "http://localhost:7002/index/status" "indexing"
wait_ready "http://localhost:7003/search/filters" "search"
docker compose ps
pass "mongo, ingestion, indexing and search are up and healthy"

echo "== two real books through the task list, submitted from inside the compose network =="
run1="$(run_control -ids 1342,84 2>&1)" || { echo "$run1"; fail "control run failed"; }
[ "$(summary_field "$run1" indexed)" = "2" ] || { echo "$run1"; fail "expected 2 indexed books"; }
datalake_count="$(curl -fsS http://localhost:7001/ingest/list | grep -o '"count":[0-9]*' | cut -d: -f2)"
indexed_count="$(curl -fsS http://localhost:7002/index/status | grep -o '"books_indexed":[0-9]*' | cut -d: -f2)"
[ "$datalake_count" -ge 2 ] || fail "datalake reports $datalake_count books, expected at least 2"
[ "$indexed_count" -ge 2 ] || fail "index reports $indexed_count books, expected at least 2"
pass "books 1342 and 84 ingested, indexed and published (datalake=$datalake_count, datamart=$indexed_count)"

echo "== replayed run skips finished books =="
run2="$(run_control -ids 1342,84 2>&1)" || { echo "$run2"; fail "replayed run failed"; }
[ "$(summary_field "$run2" skipped)" = "2" ] || { echo "$run2"; fail "expected 2 skipped books"; }
pass "replayed run skips both books (idempotent, no duplicates)"

echo "== front-facing search answers from the datamart =="
curl -fsS "http://localhost:7003/search?q=adventure" >/dev/null || fail "GET /search does not answer"
filters="$(curl -fsS http://localhost:7003/search/filters)" || fail "GET /search/filters does not answer"
curl -fsS "http://localhost:7003/books/1342" >/dev/null || fail "GET /books/1342 does not answer"
curl -fsS -o /dev/null http://localhost:7003/swagger/search/index.html || fail "swagger ui does not answer"
pass "search API answers /search, /search/filters, /books/1342 and swagger"

echo "== failure recovery: a book submitted while no ingestion worker is running =="
docker compose stop ingestion >/dev/null
down_log="$(mktemp)"
docker compose --profile tools run --rm --build --no-deps control -ids 5 -wait-timeout 10m >"$down_log" 2>&1 &
control_pid=$!
sleep 5
docker compose start ingestion >/dev/null
wait "$control_pid" || { cat "$down_log"; fail "control run across the outage failed"; }
[ "$(summary_field "$(cat "$down_log")" indexed)" = "1" ] || { cat "$down_log"; fail "book 5 not indexed after recovery"; }
pass "book 5 waited on the task list while ingestion was down and was indexed once it came back"

echo "== named volumes survive container recreation =="
docker compose down >/dev/null
docker compose up -d >/dev/null
wait_ready "http://localhost:7001/ingest/list" "ingestion (recreated)"
wait_ready "http://localhost:7002/index/status" "indexing (recreated)"
wait_ready "http://localhost:7003/search/filters" "search (recreated)"
datalake_count="$(curl -fsS http://localhost:7001/ingest/list | grep -o '"count":[0-9]*' | cut -d: -f2)"
indexed_count="$(curl -fsS http://localhost:7002/index/status | grep -o '"books_indexed":[0-9]*' | cut -d: -f2)"
[ "$datalake_count" -ge 3 ] || fail "datalake lost books after recreation (count=$datalake_count)"
[ "$indexed_count" -ge 3 ] || fail "datamart lost books after recreation (count=$indexed_count)"
run4="$(run_control -discover 2>&1)" || { echo "$run4"; fail "discover after recreation failed"; }
[ "$(summary_field "$run4" skipped)" = "3" ] || { echo "$run4"; fail "expected 3 skipped books after recreation"; }
pass "containers recreated, datalake, datamart and task list intact"

echo "== teardown =="
docker compose --profile tools down -v >/dev/null
pass "stack removed with its volumes"

echo "ALL COMPOSE E2E CHECKS PASSED"
