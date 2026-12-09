#!/usr/bin/env bash
# Runs one block of the experiment (DECISIONS.md #28) from the computer that drives the load: k6
# against the gateway, an update batch with its freshness probe (control -batch) and, in a fault
# block, the integrity reconciliation (control -reconcile) during and after the fault.
#
#   scripts/block.sh scaling <run_id> <machine> <batch> [cluster-file]
#   scripts/block.sh fault   <run_id> <machine> <batch> <failed-machines> [cluster-file]
#
# machine is this computer's name in the cluster file: control runs there (scripts/node.sh
# control). failed-machines is a comma list, e.g. pc-1424,pc-1416.
# scaling: WARMUP_S seconds of k6 at CLIENTS clients, discarded; REPETITIONS runs of k6 at LEVELS
#   clients (RAMP_S up, HOLD_S measured per level); then the batch is submitted while k6 holds
#   CLIENTS clients, and k6 stops once every book is visible on every ready search instance.
# fault: picks second 0, LEAD_S seconds ahead, and prints the command each failed machine runs:
#   scripts/fault.sh kill at second KILL_AT_S, then restore at RESTORE_AT_S. k6 holds CLIENTS
#   clients from K6_LEAD_S seconds before second 0 to WINDOW_S; until the kill only searches run
#   (the healthy baseline). control -batch starts at second 0 and submits the batch BATCH_LEAD_S
#   seconds before the kill (-submit-at), so its ingest and index tasks are still in flight when
#   the machines fail; its probe logs every change of the ready instances until WINDOW_S.
#   control -reconcile runs at DURING_AT_S, with the machines down, and again once the window
#   ends; if it found no retried task, the block warns that the takeover was not observed.
# Everything goes to results/<run_id>/, which must not hold a block yet: block.txt (settings, the
# machine's kind and the design as scripts/node.sh env reports them, and the UTC time of every
# step), k6-<step>.txt/.json/.csv/_shards.csv, k6-<step>-raw.csv.gz (the
# duration, status and error of every request of the fixed-rate parts, and the client count, at
# millisecond times, for the second-by-second timeline) and control-<step>.txt.
# Then scripts/collect.sh send takes it off the lab with the machine's logs and samples.
# Settings from the environment, with their defaults: GATEWAY_URL (http://<infra ip>:7003),
# CLIENTS (25), LEVELS (1,25,100,200), REPETITIONS (3), RAMP_S (10), HOLD_S (30), WARMUP_S (20),
# UPDATE_MAX_S (900), LEAD_S (120), K6_LEAD_S (30), KILL_AT_S (60), BATCH_LEAD_S (1),
# DURING_AT_S (150), RESTORE_AT_S (180), WINDOW_S (480), K6_API_PORT (6565), K6_IMAGE
# (grafana/k6:2.4.0, used when k6 is not installed), SEND (yes; no skips collect.sh send) and
# CONTROL_CMD, the command that runs control (default: scripts/node.sh control <machine>
# <cluster-file> --).
# Works unchanged in Git Bash on Windows and in bash on Linux.
set -euo pipefail
export MSYS_NO_PATHCONV=1

repo="$(cd "$(dirname "$0")/.." && pwd)"
CLIENTS="${CLIENTS:-25}"
LEVELS="${LEVELS:-1,25,100,200}"
REPETITIONS="${REPETITIONS:-3}"
RAMP_S="${RAMP_S:-10}"
HOLD_S="${HOLD_S:-30}"
WARMUP_S="${WARMUP_S:-20}"
UPDATE_MAX_S="${UPDATE_MAX_S:-900}"
LEAD_S="${LEAD_S:-120}"
K6_LEAD_S="${K6_LEAD_S:-30}"
KILL_AT_S="${KILL_AT_S:-60}"
BATCH_LEAD_S="${BATCH_LEAD_S:-1}"
DURING_AT_S="${DURING_AT_S:-150}"
RESTORE_AT_S="${RESTORE_AT_S:-180}"
WINDOW_S="${WINDOW_S:-480}"
K6_API_PORT="${K6_API_PORT:-6565}"
K6_IMAGE="${K6_IMAGE:-grafana/k6:2.4.0}"

die() { echo "block.sh: $*" >&2; exit 1; }

usage() {
  sed -n '2,/^# Works unchanged/p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

check_name() {
  [[ "$2" =~ ^[A-Za-z0-9][A-Za-z0-9._,-]*$ ]] || die "invalid $1 '$2': use letters, digits, '.', '_', ',' and '-'"
}

check_settings() {
  local name
  for name in CLIENTS REPETITIONS RAMP_S HOLD_S WARMUP_S UPDATE_MAX_S LEAD_S K6_LEAD_S KILL_AT_S BATCH_LEAD_S \
    DURING_AT_S RESTORE_AT_S WINDOW_S K6_API_PORT; do
    [[ "${!name}" =~ ^[0-9]+$ ]] || die "$name must be a whole number of seconds or clients, got '${!name}'"
  done
  [[ "$LEVELS" =~ ^[0-9]+(,[0-9]+)*$ ]] || die "LEVELS must be a comma list of client counts, got '$LEVELS'"
  [[ "$K6_LEAD_S" -gt "$RAMP_S" && "$LEAD_S" -gt "$K6_LEAD_S" ]] || die "need RAMP_S < K6_LEAD_S < LEAD_S"
  [[ "$KILL_AT_S" -lt "$DURING_AT_S" && "$DURING_AT_S" -lt "$RESTORE_AT_S" && "$RESTORE_AT_S" -lt "$WINDOW_S" ]] ||
    die "need KILL_AT_S < DURING_AT_S < RESTORE_AT_S < WINDOW_S"
  [[ "$BATCH_LEAD_S" -lt "$KILL_AT_S" ]] || die "need BATCH_LEAD_S < KILL_AT_S"
}

now() {
  date -u +%Y-%m-%dT%H:%M:%S.%3NZ
}

at_second() {
  date -u -d "@$1" +%Y-%m-%dT%H:%M:%S.000Z
}

note() {
  echo "$1 $2" >> "$block_file"
}

event() {
  note "$1" "$(now)"
  echo "block.sh: $1" >&2
}

sleep_until() {
  sleep "$(awk -v target="$1" -v now="$(date -u +%s.%N)" 'BEGIN { left = target - now; printf "%.3f", (left > 0 ? left : 0) }')"
}

gateway_url() {
  if [[ -n "${GATEWAY_URL:-}" ]]; then
    echo "${GATEWAY_URL%/}"
    return
  fi
  local infra
  infra="$(node_setting infra)"
  [[ -n "$infra" ]] || die "cannot tell the infra machine's address from scripts/node.sh env; set GATEWAY_URL"
  echo "http://${infra%%:*}:7003"
}

node_setting() {
  printf '%s\n' "$node_env" | tr ' ' '\n' | sed -n "s/^$1=//p" | head -n 1
}

setting_or_unknown() {
  local value
  value="$(node_setting "$1")"
  echo "${value:-unknown}"
}

k6_version() {
  if command -v k6 >/dev/null 2>&1; then k6 version | head -1; else echo "$K6_IMAGE (docker)"; fi
}

k6_command() {
  local settings=() setting
  while [[ "$1" != -- ]]; do settings+=("$1"); shift; done
  shift
  if command -v k6 >/dev/null 2>&1; then
    (cd "$repo" && env "${settings[@]}" k6 run --address "127.0.0.1:$K6_API_PORT" "$@")
    return
  fi
  local options=(--rm --name "boogle-k6-$$" -p "127.0.0.1:$K6_API_PORT:6565" -v "$repo_mount:/repo" -w /repo)
  [[ "$(uname -s)" != Linux ]] || options+=(--user "$(id -u):$(id -g)")
  for setting in "${settings[@]}"; do options+=(-e "$setting"); done
  docker run "${options[@]}" "$K6_IMAGE" run --address "0.0.0.0:6565" "$@"
}

k6_run() {
  local step="$1" levels="$2" hold="$3" raw="$4" scratch="dist/blocks/$run_id/$1" status=0 arguments=()
  mkdir -p "$repo/$scratch"
  [[ "$raw" != raw ]] || arguments+=(--out "csv=results/$run_id/k6-$step-raw.csv.gz")
  arguments+=(test/load/search_benchmark.js)
  event "k6_${step}_started_at"
  k6_command BASE_URL="$gateway" INDEXING_URL="${INDEXING_URL:-$gateway}" VU_LEVELS="$levels" RAMP_DURATION="${RAMP_S}s" \
    HOLD_DURATION="${hold}s" RESULTS_DIR="$scratch" K6_CSV_TIME_FORMAT=unix_milli -- "${arguments[@]}" \
    > "$results/k6-$step.txt" 2>&1 || status=$?
  event "k6_${step}_finished_at"
  note "k6_${step}_exit" "$status"
  keep_k6_reports "$repo/$scratch" "$step"
  [[ "$raw" != raw ]] || keep_request_rows "$results/k6-$step-raw.csv.gz"
}

keep_request_rows() {
  local raw="$1"
  [[ -e "$raw" ]] || return 0
  if gzip -dc "$raw" | awk -F, 'NR == 1 || $1 == "http_req_duration" || $1 == "vus"' | gzip > "$raw.tmp"; then
    mv "$raw.tmp" "$raw"
  else
    rm -f "$raw.tmp"
    echo "block.sh: could not trim $raw; it keeps every k6 metric" >&2
  fi
}

keep_k6_reports() {
  local scratch="$1" step="$2" report name
  for report in "$scratch"/search_benchmark_*; do
    [[ -e "$report" ]] || continue
    case "$report" in
      *_shards.csv) name="k6-${step}_shards.csv" ;;
      *.csv)        name="k6-$step.csv" ;;
      *.json)       name="k6-$step.json" ;;
      *)            continue ;;
    esac
    mv "$report" "$results/$name"
  done
  rm -rf "$scratch"
}

k6_api() {
  curl -fsS -m 5 "$@" "http://127.0.0.1:$K6_API_PORT/v1/status"
}

wait_for_k6_clients() {
  local deadline=$(($(date -u +%s) + 120)) vus
  while [[ "$(date -u +%s)" -lt "$deadline" ]]; do
    vus="$(k6_api 2>/dev/null | sed -n 's/.*"vus":\([0-9]*\).*/\1/p')" || true
    [[ -n "$vus" && "$vus" -ge "$CLIENTS" ]] && return 0
    sleep 1
  done
  stop_k6
  die "k6 did not reach $CLIENTS clients within 120 s; see $results/k6-update.txt"
}

stop_k6() {
  k6_api -X PATCH -H 'Content-Type: application/json' \
    --data '{"data":{"type":"status","id":"default","attributes":{"stopped":true}}}' >/dev/null ||
    echo "block.sh: could not stop k6 through its API; it stops after UPDATE_MAX_S" >&2
}

run_control() {
  local command=()
  if [[ -n "${CONTROL_CMD:-}" ]]; then
    read -ra command <<<"$CONTROL_CMD"
  else
    command=(env CONTROL_SAVE=no "$repo/scripts/node.sh" control "$machine" "$file" --)
  fi
  (cd "$repo" && "${command[@]}" "$@")
}

control_step() {
  local step="$1" status=0
  shift
  event "control_${step}_started_at"
  { echo "# control $* (block step $step)"; run_control "$@"; } > "$results/control-$step.txt" 2>&1 || status=$?
  event "control_${step}_finished_at"
  note "control_${step}_exit" "$status"
  echo "block.sh: control $step: $(awk 'NF { last = $0 } END { print last }' "$results/control-$step.txt")" >&2
}

update_batch() {
  local k6_pid
  k6_run update "$CLIENTS" "$UPDATE_MAX_S" raw &
  k6_pid=$!
  wait_for_k6_clients
  control_step batch -batch "$batch"
  stop_k6
  wait "$k6_pid" || true
}

run_scaling() {
  local repetition
  k6_run warmup "$CLIENTS" "$WARMUP_S" summary
  for repetition in $(seq 1 "$REPETITIONS"); do
    k6_run "levels-$repetition" "$LEVELS" "$HOLD_S" summary
  done
  update_batch
}

announce_fault() {
  local second_0="$1" kill_at restore_at victim
  kill_at="$(date -u -d "@$((second_0 + KILL_AT_S))" +%H:%M:%S)"
  restore_at="$(date -u -d "@$((second_0 + RESTORE_AT_S))" +%H:%M:%S)"
  note second_0 "$(at_second "$second_0")"
  note planned_kill_at "$(at_second "$((second_0 + KILL_AT_S))")"
  note planned_restore_at "$(at_second "$((second_0 + RESTORE_AT_S))")"
  echo "Second 0 is $(date -u -d "@$second_0" +%H:%M:%S) UTC. At each failed machine, run now (it waits for its seconds):"
  for victim in ${failed//,/ }; do
    echo "  $victim:  scripts/fault.sh kill $run_id $victim --at $kill_at && scripts/fault.sh restore $run_id $victim --at $restore_at"
  done
  echo "When the block ends, also run scripts/collect.sh send $run_id <machine> at each of them."
}

run_fault() {
  local second_0 k6_pid batch_pid
  second_0=$(($(date -u +%s) + LEAD_S))
  announce_fault "$second_0"
  sleep_until $((second_0 - K6_LEAD_S))
  k6_run fault "$CLIENTS" $((WINDOW_S + K6_LEAD_S - RAMP_S)) raw &
  k6_pid=$!
  sleep_until "$second_0"
  # control starts now and waits for the submission moment itself: its container takes a few
  # seconds to start, which would otherwise push the batch past the kill.
  control_step batch -batch "$batch" -submit-at "$(at_second $((second_0 + KILL_AT_S - BATCH_LEAD_S)))" \
    -hold "$((WINDOW_S - KILL_AT_S + BATCH_LEAD_S))s" &
  batch_pid=$!
  sleep_until $((second_0 + DURING_AT_S))
  control_step reconcile-during -reconcile
  wait "$k6_pid" || true
  wait "$batch_pid" || true
  control_step reconcile-after -reconcile
  check_takeover $((second_0 + KILL_AT_S))
}

# A fault run must catch tasks in flight on the failed machines (DECISIONS.md #28): when the last
# reconciliation lists no retried task claimed again at or after the planned kill, the takeover was
# not observed and the run is repeated. Retries from before the kill (an earlier run on the same
# cluster) do not count: on 2026-12-09 they hid a fault run that caught no task.
check_takeover() {
  local kill_at retried
  kill_at="$(at_second "$1")"
  retried="$(awk -v kill_at="$kill_at" '/\[CONTROL\] task retried/ {
      if (match($0, /claimed_at=[^ ]+/) && substr($0, RSTART + 11, RLENGTH - 11) >= kill_at) count++
    } END { print count + 0 }' "$results/control-reconcile-after.txt" 2>/dev/null || echo 0)"
  [[ "$retried" == 0 ]] || return 0
  echo "block.sh: WARNING: no task was in flight on the failed machines: takeover not observed." \
    "Repeat this fault run as $run_id-2 (RUNBOOK.md)." >&2
}

start_block() {
  mkdir -p "$results"
  [[ ! -e "$block_file" ]] || die "$block_file exists: a run folder holds one block (use another run_id)"
  {
    echo "run $run_id"
    echo "block $kind"
    echo "machine $machine"
    echo "machine_kind $(setting_or_unknown kind)"
    echo "design $(setting_or_unknown design | sed 's/^<none>$/none/')"
    echo "hostname $(hostname)"
    echo "batch $batch"
    [[ "$kind" != fault ]] || echo "failed $failed"
    echo "gateway $gateway"
    echo "k6 $(k6_version)"
    echo "clients $CLIENTS levels $LEVELS repetitions $REPETITIONS ramp_s $RAMP_S hold_s $HOLD_S warmup_s $WARMUP_S"
    [[ "$kind" != fault ]] ||
      echo "lead_s $LEAD_S k6_lead_s $K6_LEAD_S kill_at_s $KILL_AT_S batch_lead_s $BATCH_LEAD_S during_at_s $DURING_AT_S restore_at_s $RESTORE_AT_S window_s $WINDOW_S"
  } > "$block_file"
  event block_started_at
}

finish_block() {
  event block_finished_at
  if [[ "${SEND:-yes}" == no ]]; then
    echo "block.sh: results in $results (SEND=no: not sent)" >&2
    return
  fi
  "$repo/scripts/collect.sh" send "$run_id" "$machine" "$file"
}

main() {
  [[ $# -ge 4 ]] || usage
  kind="$1" run_id="$2" machine="$3" batch="$4" failed=""
  shift 4
  case "$kind" in
    scaling) [[ $# -le 1 ]] || usage ;;
    fault)   [[ $# -ge 1 && $# -le 2 ]] || usage; failed="$1"; shift; check_name failed-machines "$failed" ;;
    *)       usage ;;
  esac
  file="${1:-${CLUSTER_FILE:-$repo/deploy/cluster/lab.hosts}}"
  check_name run_id "$run_id"
  check_name machine "$machine"
  check_name batch "$batch"
  check_settings
  command -v docker >/dev/null 2>&1 || die "docker is not available on this computer"
  repo_mount="$(cd "$repo" && { pwd -W 2>/dev/null || pwd; })"
  results="$repo/results/$run_id"
  block_file="$results/block.txt"
  node_env="$("$repo/scripts/node.sh" env "$machine" "$file" 2>/dev/null || true)"
  gateway="$(gateway_url)"
  start_block
  if [[ "$kind" == scaling ]]; then run_scaling; else run_fault; fi
  finish_block
}

main "$@"
