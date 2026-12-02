#!/usr/bin/env bash
# End-to-end evidence of the shared task list (DECISIONS.md #16): it builds the worker and control
# binaries, starts one ingestion worker and one indexing worker on high ports over a temporary local
# datalake and a fresh MongoDB database, and asserts that books submitted by the Control Module are
# pulled, chained and finished by the workers; that a replayed run skips them; that an unknown book
# fails once and can be offered again; and that every task log line names its task and node.
#
# Needs a MongoDB reachable at MONGO_URI (default mongodb://localhost:27017), a replica set of one
# member as in docs/mongodb.md (DECISIONS.md #26), e.g.
#   docker run -d --name boogle-mongo -p 27017:27017 mongo:7 --replSet boogle --bind_ip_all
#   docker exec boogle-mongo mongosh --quiet --eval "rs.initiate({_id: 'boogle', members: [{_id: 0, host: 'localhost:27017'}]})"
# and the Gutenberg mirror the ingestion worker downloads from: the official one by default, or the
# team's local copy with BASE_URL=http://localhost:8080 (go run ./cmd/corpus serve).
set -euo pipefail

MIRROR_ARGS=()
if [ -n "${BASE_URL:-}" ]; then
  MIRROR_ARGS=(-base-url "$BASE_URL")
fi
INGESTION_PORT="${INGESTION_PORT:-17001}"
INDEXING_PORT="${INDEXING_PORT:-17002}"
export MONGO_URI="${MONGO_URI:-mongodb://localhost:27017}"
export MONGO_DATABASE="boogle_e2e_control_$(date +%s)"
WORK_DIR="$(mktemp -d)"
BIN_DIR="$WORK_DIR/bin"
LOG_DIR="$WORK_DIR/logs"
DATALAKE_DIR="$WORK_DIR/datalake"
mkdir -p "$BIN_DIR" "$LOG_DIR"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

pass() {
  echo "PASS: $*"
}

cleanup() {
  kill "${INGESTION_PID:-}" "${INDEXING_PID:-}" 2>/dev/null || true
}
trap cleanup EXIT

wait_ready() {
  local url="$1"
  local name="$2"
  for _ in $(seq 1 60); do
    if curl -fsS "$url" >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.5
  done
  fail "$name never answered $url"
}

run_control() {
  "$BIN_DIR/control" -ingestion-url "http://localhost:$INGESTION_PORT" -wait-timeout 5m "$@"
}

summary_field() {
  local log_file="$1"
  local field="$2"
  grep -o "${field}=[0-9]*" "$log_file" | tail -1 | cut -d= -f2
}

echo "== building the worker and control binaries =="
go build -o "$BIN_DIR/worker" ./cmd/worker
go build -o "$BIN_DIR/control" ./cmd/control
pass "worker and control binaries built (task list in database $MONGO_DATABASE)"

echo "== starting one ingestion and one indexing worker on high ports =="
"$BIN_DIR/worker" -roles ingestion -node e2e-ingest -addr ":$INGESTION_PORT" -datalake "$DATALAKE_DIR" "${MIRROR_ARGS[@]}" >"$LOG_DIR/ingestion.log" 2>&1 &
INGESTION_PID=$!
"$BIN_DIR/worker" -roles indexing -node e2e-index -addr ":$INDEXING_PORT" -datalake "$DATALAKE_DIR" >"$LOG_DIR/indexing.log" 2>&1 &
INDEXING_PID=$!
wait_ready "http://localhost:$INGESTION_PORT/ingest/list" "ingestion"
wait_ready "http://localhost:$INDEXING_PORT/index/status" "indexing"
pass "both workers answer their documented status routes"

echo "== two real books go through the task list =="
run_control -ids 1342,84 >"$LOG_DIR/control_run1.log" 2>&1 || { cat "$LOG_DIR/control_run1.log"; fail "first run failed"; }
[ "$(summary_field "$LOG_DIR/control_run1.log" indexed)" = "2" ] || fail "first run did not report 2 indexed books"
datalake_count="$(curl -fsS "http://localhost:$INGESTION_PORT/ingest/list" | grep -o '"count":[0-9]*' | cut -d: -f2)"
indexed_count="$(curl -fsS "http://localhost:$INDEXING_PORT/index/status" | grep -o '"books_indexed":[0-9]*' | cut -d: -f2)"
[ "$datalake_count" -ge 2 ] || fail "datalake reports $datalake_count books, expected at least 2"
[ "$indexed_count" -ge 2 ] || fail "index reports $indexed_count books, expected at least 2"
pass "workers agree: datalake has $datalake_count books, index has $indexed_count"

for book in 1342 84; do
  grep -q "task done.*task_id=ingest:$book " "$LOG_DIR/ingestion.log" || fail "no finished ingest task of book $book in the ingestion log"
  grep -q "task done.*task_id=index:$book " "$LOG_DIR/indexing.log" || fail "no finished index task of book $book in the indexing log"
done
grep "task done" "$LOG_DIR/ingestion.log" | grep -qv "node=e2e-ingest" && fail "an ingest task log line does not name node e2e-ingest"
grep "task done" "$LOG_DIR/indexing.log" | grep -qv "node=e2e-index" && fail "an index task log line does not name node e2e-index"
pass "each book was ingested by e2e-ingest and indexed by e2e-index, with task IDs in the logs"

echo "== a replayed run skips finished books =="
run_control -ids 1342,84 >"$LOG_DIR/control_run2.log" 2>&1 || { cat "$LOG_DIR/control_run2.log"; fail "replayed run failed"; }
[ "$(summary_field "$LOG_DIR/control_run2.log" skipped)" = "2" ] || fail "replayed run did not skip both books"
[ "$(summary_field "$LOG_DIR/control_run2.log" indexed)" = "0" ] || fail "replayed run indexed a book again"
pass "replayed run skips both books"

echo "== permanent failure: an unknown book fails once and can be offered again =="
run_control -ids 999999999 >"$LOG_DIR/control_run3.log" 2>&1 || { cat "$LOG_DIR/control_run3.log"; fail "unknown-book run failed"; }
[ "$(summary_field "$LOG_DIR/control_run3.log" failed)" = "1" ] || fail "unknown book was not reported as failed"
[ "$(grep -c "task_id=ingest:999999999.*attempt=1" "$LOG_DIR/ingestion.log")" -ge 1 ] || fail "unknown book was never claimed"
grep -q "task_id=ingest:999999999.*attempt=2" "$LOG_DIR/ingestion.log" && fail "a permanent failure was retried"
run_control -retry-failed >"$LOG_DIR/control_run4.log" 2>&1 || { cat "$LOG_DIR/control_run4.log"; fail "retry-failed run failed"; }
grep -q "failed tasks offered again.*books=1" "$LOG_DIR/control_run4.log" || fail "retry-failed did not offer the unknown book again"
[ "$(summary_field "$LOG_DIR/control_run4.log" failed)" = "1" ] || fail "the unknown book did not fail again"
pass "unknown book failed without retries, and -retry-failed offered it once more"

echo "== discovery mode: candidates come from GET /ingest/list =="
run_control -discover >"$LOG_DIR/control_run5.log" 2>&1 || { cat "$LOG_DIR/control_run5.log"; fail "discover run failed"; }
grep -q "discovered complete books" "$LOG_DIR/control_run5.log" || fail "discover run listed no books"
[ "$(summary_field "$LOG_DIR/control_run5.log" skipped)" = "2" ] || fail "discover run did not skip the two indexed books"
pass "discover run reads the datalake listing and skips finished books"

echo "ALL E2E CHECKS PASSED"
echo "evidence under $WORK_DIR (task list in database $MONGO_DATABASE)"
