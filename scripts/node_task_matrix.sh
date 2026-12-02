#!/usr/bin/env bash
# Builds the node-by-task matrix of statement §2.2 from the worker logs of one run, as collected by
# scripts/collect.sh into results/<run_id>/<machine>/boogle-<machine>-worker-1.txt. For each worker
# it counts the ingestion, indexing and publish tasks it finished ([TASKS] task done) and the
# searches it served ([HTTP] request with path=/search), with one task ID and one request ID as
# examples; then it checks that every book was ingested and indexed exactly once, and counts the
# books indexed on another machine than the one that ingested them. Every log line it reads names
# its node (DECISIONS.md #19). Prints Markdown, ready for the run's README.md and the report.
#   scripts/node_task_matrix.sh results/lab-2026-12-02-base
# The worker logs cover the container's whole life, so a run collected after an earlier run on the
# same cluster includes that run's tasks too: say so where the table is used.
set -euo pipefail

die() {
  echo "node_task_matrix.sh: $*" >&2
  exit 1
}

run_dir="${1:-}"
[[ -n "$run_dir" && -d "$run_dir" ]] || die "usage: scripts/node_task_matrix.sh results/<run_id>"
mapfile -t logs < <(find "$run_dir" -name 'boogle-*-worker-1.txt' | sort)
[[ ${#logs[@]} -gt 0 ]] || die "no worker log (boogle-*-worker-1.txt) under $run_dir"

worker_events() {
  local log
  for log in "${logs[@]}"; do
    grep -h -E 'msg="\[TASKS\] task done"|msg="\[HTTP\] request".* path=/search' "$log" || true
  done
}

worker_events | awk '
function field(name,    pattern, start) {
  pattern = " " name "="
  start = index($0, pattern)
  if (start == 0) return ""
  value = substr($0, start + length(pattern))
  sub(/ .*/, "", value)
  return value
}
{
  node = field("node")
  if (node == "") next
  nodes[node] = 1
  if ($0 ~ /\[TASKS\] task done/) {
    id = field("task_id")
    split(id, part, ":")
    kind = part[1]; book = part[2]
    done[node, kind]++
    if (example[node, kind] == "") example[node, kind] = id
    times[kind, book]++
    if (kind == "ingest") ingested_by[book] = node
    if (kind == "index") indexed_by[book] = node
  } else {
    searches[node]++
    if (example[node, "search"] == "") example[node, "search"] = field("request_id")
  }
}
END {
  print "| Worker | Ingestion tasks | Indexing tasks | Publish tasks | Searches served | Example IDs |"
  print "|---|---|---|---|---|---|"
  count = 0
  for (node in nodes) sorted[++count] = node
  for (i = 1; i <= count; i++) for (j = i + 1; j <= count; j++) if (sorted[j] < sorted[i]) { swap = sorted[i]; sorted[i] = sorted[j]; sorted[j] = swap }
  for (i = 1; i <= count; i++) {
    node = sorted[i]
    ids = ""
    split("ingest index publish search", kinds, " ")
    for (k = 1; k <= 4; k++) if (example[node, kinds[k]] != "") ids = ids (ids == "" ? "" : ", ") "`" (kinds[k] == "search" ? "request_id=" : "") example[node, kinds[k]] "`"
    printf "| `%s` | %d | %d | %d | %d | %s |\n", node, done[node, "ingest"], done[node, "index"], done[node, "publish"], searches[node], ids
  }
  books = 0; repeated = 0; across = 0; missing = 0
  for (book in ingested_by) { books++; if (!(book in indexed_by)) missing++ }
  for (key in times) if (times[key] > 1) repeated++
  for (book in indexed_by) if ((book in ingested_by) && ingested_by[book] != indexed_by[book]) across++
  print ""
  printf "- Books ingested: %d; ingested but not indexed: %d.\n", books, missing
  printf "- Tasks finished more than once: %d.\n", repeated
  printf "- Books indexed on another machine than the one that ingested them: %d.\n", across
}'
