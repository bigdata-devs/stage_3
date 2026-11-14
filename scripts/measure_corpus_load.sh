#!/usr/bin/env bash
# Measures how long one corpus set takes to load (ingest + index) from the local book mirror, the
# number that fixes the corpus sizes in DECISIONS.md #7. It starts a fresh, throwaway compose
# project (its own volumes, so no other stack's data is touched), submits every book of the set to the
# shared task list through the Control Module, waits until the workers have ingested and indexed them,
# and prints the Control Module's run summary. Concurrency is the workers' own: -workers of the
# ingestion role and -max-concurrent-updates of the indexing role (DECISIONS.md #16).
#
# Usage, from the repository root, with the mirror served in another terminal
# (go run ./cmd/corpus serve) and Docker running:
#   scripts/measure_corpus_load.sh               load the base set
#   scripts/measure_corpus_load.sh smoke         load the smoke set (quick rehearsal)
#
# Environment (all optional):
#   CORPUS_MIRROR_URL  mirror URL as seen from the containers         default http://host.docker.internal:8080
#   PROJECT            compose project name of the throwaway stack    default boogle-load
#   KEEP               set to 1 to leave the stack and its volumes up  default 0
#
# The full log goes to test/load/results/corpus_load_<set>_<UTC time>.log (ignored by Git).
set -euo pipefail

SET="${1:-base}"
PROJECT="${PROJECT:-boogle-load}"
KEEP="${KEEP:-0}"
MANIFEST="corpus/manifest.csv"
export CORPUS_MIRROR_URL="${CORPUS_MIRROR_URL:-http://host.docker.internal:8080}"

compose() {
  docker compose -p "$PROJECT" -f docker-compose.yml -f deploy/compose.local-mirror.yml "$@"
}

ids="$(awk -F, -v set="$SET" 'NR > 1 && $1 == set { print $2 }' "$MANIFEST" | paste -sd, -)"
if [ -z "$ids" ]; then
  echo "FAIL: no books of set '$SET' in $MANIFEST" >&2
  exit 2
fi
if ! curl -fsS -o /dev/null --max-time 5 http://localhost:8080/healthz; then
  echo "FAIL: the mirror does not answer on localhost:8080; run: go run ./cmd/corpus serve" >&2
  exit 1
fi

mkdir -p test/load/results
log="test/load/results/corpus_load_${SET}_$(date -u +%Y%m%dT%H%M%SZ).log"
books="$(tr ',' '\n' <<<"$ids" | wc -l | tr -d ' ')"

{
  echo "== corpus load: set $SET, $books books, mirror $CORPUS_MIRROR_URL =="
  echo "== host: $(uname -srm), $(nproc 2>/dev/null || echo '?') CPUs; docker $(docker version --format '{{.Server.Version}}') =="
  echo "== git: $(git rev-parse --short HEAD) =="
} | tee "$log"

compose --profile tools down -v --remove-orphans >/dev/null 2>&1 || true
compose up -d --build --wait 2>&1 | tee -a "$log"
compose --profile tools run --rm --build control -ids "$ids" 2>&1 | tee -a "$log"
echo "== GET /index/status: $(curl -fsS --max-time 10 http://localhost:7002/index/status || echo '?') ==" | tee -a "$log"

if [ "$KEEP" != 1 ]; then
  compose --profile tools down -v --remove-orphans >/dev/null 2>&1
fi
echo "== log: $log =="
