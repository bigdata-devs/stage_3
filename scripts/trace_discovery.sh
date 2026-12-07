#!/usr/bin/env bash
# Discovery trace (statement §3.3, DECISIONS.md #18): one search instance joins the routing pool,
# becomes unavailable and leaves it, then recovers and serves traffic again, while a steady stream
# of searches goes through the gateway. For every phase it records, in milliseconds after the
# action, when Consul's health state changed, when the gateway's rendered routing pool changed and
# when the instance served (or stopped serving) requests, plus every request's status, serving node
# and request ID. Everything lands in results/<run_id>/.
#
# Consul and the routing pool are polled in a loop, and each change is timed when the probe that
# first saw it returned, so the resolution is one loop. In Git Bash on Windows, where every process
# start is slow, a loop takes 1-3 s and the order of two changes inside one loop means nothing:
# reported propagation times come from runs on the Linux lab machines.
#
# Default actions drive the local compose stack (docker compose up -d --build first):
#   join     docker compose up -d --no-recreate --scale search=<current+1>
#   leave    docker kill <node>        (an unavailable instance, not a graceful stop)
#   recover  docker start <node>
# In the lab, run it on the gateway machine and give the node and the three actions explicitly,
# for example through ssh to the worker's machine. JOIN_CMD runs in the background, so a command
# that blocks until the instance is healthy (node.sh up) does not delay the measurements; the
# trace waits for it at the end of the join phase:
#   NODE=lab-pc-3 JOIN_CMD='ssh lab-pc-3 ./start-search.sh' LEAVE_CMD='ssh lab-pc-3 docker kill boogle-search' \
#   RECOVER_CMD='ssh lab-pc-3 docker start boogle-search' COLLECT_COMPOSE_LOGS=0 scripts/trace_discovery.sh
#
# Environment: CONSUL_URL (http://localhost:8500), ROUTING_URL (http://localhost:8081/routing),
# GATEWAY_URL (http://localhost:7003), QUERY_PATH (/search?q=whale), PHASE_TIMEOUT_S (90),
# RUN_ID (discovery_<UTC time>), OUT_DIR (results/<run_id>), COLLECT_COMPOSE_LOGS (1).
set -euo pipefail

CONSUL_URL="${CONSUL_URL:-http://localhost:8500}"
ROUTING_URL="${ROUTING_URL:-http://localhost:8081/routing}"
GATEWAY_URL="${GATEWAY_URL:-http://localhost:7003}"
QUERY_PATH="${QUERY_PATH:-/search?q=whale}"
PHASE_TIMEOUT_S="${PHASE_TIMEOUT_S:-90}"
RUN_ID="${RUN_ID:-discovery_$(date -u +%Y%m%dT%H%M%SZ)}"
OUT_DIR="${OUT_DIR:-results/$RUN_ID}"
COLLECT_COMPOSE_LOGS="${COLLECT_COMPOSE_LOGS:-1}"
NODE="${NODE:-}"
JOIN_CMD="${JOIN_CMD:-}"
LEAVE_CMD="${LEAVE_CMD:-}"
RECOVER_CMD="${RECOVER_CMD:-}"

fail() {
  echo "FAIL: $*" >&2
  exit 1
}

now_ms() {
  date +%s%3N
}

describe_source() {
  local manifest
  manifest="$(cd "$(dirname "$0")/.." && pwd)/.bundle/manifest.txt"
  if git rev-parse HEAD >/dev/null 2>&1; then
    echo "commit=$(git rev-parse HEAD)"
    echo "tag=$(git describe --tags --exact-match 2>/dev/null || echo none)"
  elif [ -f "$manifest" ]; then
    echo "commit=$(awk '$1 == "commit" { print $2 }' "$manifest")"
    echo "tag=$(awk '$1 == "ref" { print $2 }' "$manifest")"
  else
    echo "commit=unknown"
    echo "tag=none"
  fi
}

search_ids() {
  curl -fsS "$CONSUL_URL/v1/health/checks/boogle-search" | grep -o '"ServiceID": *"boogle-search-[^"]*"' |
    sed 's/.*"boogle-search-\([^"]*\)"/\1/' | sort -u || true
}

consul_status() {
  local status
  status="$(curl -fsS -G "$CONSUL_URL/v1/health/checks/boogle-search" \
    --data-urlencode "filter=ServiceID == \"boogle-search-$1\"" | grep -o '"Status": *"[a-z]*"' | head -1 |
    sed 's/.*"\([a-z]*\)"$/\1/' || true)"
  echo "${status:-absent}"
}

routing_state() {
  if curl -fsS "$ROUTING_URL" | grep -q "# boogle-search-$1\$"; then echo in; else echo out; fi
}

routing_members() {
  curl -fsS "$ROUTING_URL" | grep -o '# boogle-search-.*' | sed 's/# boogle-search-//' | tr '\n' ' ' || true
}

traffic() {
  local started headers status served id
  while :; do
    started="$(now_ms)"
    headers="$(curl -s -m 3 -o /dev/null -D - "$GATEWAY_URL$QUERY_PATH" | tr -d '\r' || true)"
    status="$(head -1 <<<"$headers" | cut -d' ' -f2)"
    served="$(grep -i '^x-served-by:' <<<"$headers" | cut -d' ' -f2 || true)"
    id="$(grep -i '^x-request-id:' <<<"$headers" | cut -d' ' -f2 || true)"
    echo "$started ${status:-000} ${served:--} ${id:--}" >>"$OUT_DIR/requests.log"
    sleep 0.1
  done
}

record() {
  local phase="$1" event="$2" node="$3" at="$4" action="$5"
  echo "$phase,$event,$node,$at,$((at - action))" >>"$OUT_DIR/events.csv"
  printf '  %-24s +%6d ms\n' "$event" "$((at - action))"
}

sample() {
  local phase="$1" node="$2" status="$3" routing="$4" at="$5"
  local line="$status $routing"
  if [ "$line" != "${LAST_SAMPLE:-}" ]; then
    echo "$at $phase $node consul=$status routing=$routing pool=[$(routing_members)]" >>"$OUT_DIR/states.log"
    LAST_SAMPLE="$line"
  fi
}

wait_state() {
  local phase="$1" node="$2" action="$3" want_status="$4" want_routing="$5"
  local deadline=$(($(now_ms) + PHASE_TIMEOUT_S * 1000)) status routing status_at routing_at status_done="" routing_done=""
  while :; do
    status="$(consul_status "$node")"
    status_at="$(now_ms)"
    routing="$(routing_state "$node")"
    routing_at="$(now_ms)"
    sample "$phase" "$node" "$status" "$routing" "$routing_at"
    if [ -z "$status_done" ] && [[ "$status" =~ ^($want_status)$ ]]; then
      status_done=1
      record "$phase" "consul_$status" "$node" "$status_at" "$action"
    fi
    if [ -z "$routing_done" ] && [ "$routing" = "$want_routing" ]; then
      routing_done=1
      record "$phase" "routing_$routing" "$node" "$routing_at" "$action"
    fi
    [ -z "$status_done" ] || [ -z "$routing_done" ] || return 0
    [ "$routing_at" -lt "$deadline" ] || fail "$phase: $node did not reach consul=$want_status routing=$want_routing"
    sleep 0.2
  done
}

wait_served() {
  local phase="$1" node="$2" action="$3"
  local deadline=$(($(now_ms) + PHASE_TIMEOUT_S * 1000)) first
  while :; do
    first="$(awk -v since="$action" -v node="$node" '$1 >= since && $2 == 200 && $3 == node { print $1; exit }' "$OUT_DIR/requests.log")"
    if [ -n "$first" ]; then
      record "$phase" "first_request_served" "$node" "$first" "$action"
      return
    fi
    [ "$(now_ms)" -lt "$deadline" ] || fail "$phase: no request reached $node"
    sleep 0.2
  done
}

wait_registered() {
  for _ in $(seq 1 $((PHASE_TIMEOUT_S * 5))); do
    if search_ids | grep -qxF "$NODE"; then return 0; fi
    sleep 0.2
  done
  fail "join: $NODE did not register in Consul"
}

join_instance() {
  local before replicas
  before="$(search_ids | tr '\n' ' ')"
  if [ -n "$JOIN_CMD" ]; then
    bash -c "$JOIN_CMD" >>"$OUT_DIR/actions.log" 2>&1 &
    JOIN_PID=$!
    wait_registered
    return
  fi
  replicas="$(docker compose ps -q search | wc -l | tr -d ' ')"
  docker compose up -d --no-recreate --scale "search=$((replicas + 1))" search >>"$OUT_DIR/actions.log" 2>&1
  for _ in $(seq 1 $((PHASE_TIMEOUT_S * 5))); do
    NODE="$(search_ids | grep -vxF -f <(tr ' ' '\n' <<<"$before" | grep .) || true)"
    NODE="$(head -1 <<<"$NODE")"
    [ -z "$NODE" ] || return 0
    sleep 0.2
  done
  fail "join: no new boogle-search instance registered in Consul"
}

act() {
  local custom="$1" fallback="$2"
  if [ -n "$custom" ]; then
    bash -c "$custom" >>"$OUT_DIR/actions.log" 2>&1
  else
    docker "$fallback" "$NODE" >>"$OUT_DIR/actions.log" 2>&1
  fi
}

phase_requests() {
  local from="$1" to="$2"
  awk -v from="$from" -v to="$to" -v node="$NODE" '$1 >= from && $1 < to {
      total++; if ($2 != 200) failed++; if ($3 == node) by_node++
    } END { printf "requests=%d failed=%d served_by_node=%d", total, failed, by_node }' "$OUT_DIR/requests.log"
}

collect() {
  curl -fsS "$CONSUL_URL/v1/health/checks/boogle-search" >"$OUT_DIR/consul_checks_end.json" || true
  curl -fsS "$ROUTING_URL" >"$OUT_DIR/routing_end.conf" || true
  if [ "$COLLECT_COMPOSE_LOGS" = "1" ]; then
    docker compose logs --no-log-prefix nginx >"$OUT_DIR/gateway.log" 2>&1 || true
    docker compose logs --timestamps search >"$OUT_DIR/search.log" 2>&1 || true
  fi
}

mkdir -p "$OUT_DIR"
[ -z "$JOIN_CMD" ] || [ -n "$NODE" ] || fail "JOIN_CMD needs NODE, the -node of the instance it starts"
curl -fsS "$GATEWAY_URL$QUERY_PATH" >/dev/null || fail "the gateway does not answer $GATEWAY_URL$QUERY_PATH"
{
  echo "run_id=$RUN_ID"
  echo "started_utc=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  describe_source
  echo "consul=$CONSUL_URL routing=$ROUTING_URL gateway=$GATEWAY_URL query=$QUERY_PATH"
} >"$OUT_DIR/run.txt"
echo "phase,event,node,epoch_ms,ms_after_action" >"$OUT_DIR/events.csv"
: >"$OUT_DIR/requests.log"
: >"$OUT_DIR/states.log"

traffic &
TRAFFIC_PID=$!
trap 'kill "$TRAFFIC_PID" 2>/dev/null || true' EXIT
echo "== discovery trace $RUN_ID -> $OUT_DIR =="
echo "pool before: [$(routing_members)]"

echo "== join: a new search instance =="
JOIN_AT="$(now_ms)"
join_instance
echo "  node $NODE"
record join registered "$NODE" "$(now_ms)" "$JOIN_AT"
wait_state join "$NODE" "$JOIN_AT" passing in
wait_served join "$NODE" "$JOIN_AT"
[ -z "${JOIN_PID:-}" ] || wait "$JOIN_PID" || fail "join: JOIN_CMD failed (see $OUT_DIR/actions.log)"

echo "== leave: $NODE becomes unavailable =="
LEAVE_AT="$(now_ms)"
act "$LEAVE_CMD" kill
wait_state leave "$NODE" "$LEAVE_AT" "critical|absent" out

echo "== recover: $NODE comes back =="
sleep 2
RECOVER_AT="$(now_ms)"
act "$RECOVER_CMD" start
wait_state recover "$NODE" "$RECOVER_AT" passing in
wait_served recover "$NODE" "$RECOVER_AT"
sleep 2
END_AT="$(now_ms)"

kill "$TRAFFIC_PID" 2>/dev/null || true
wait "$TRAFFIC_PID" 2>/dev/null || true
collect
{
  echo "join    $(phase_requests "$JOIN_AT" "$LEAVE_AT")"
  echo "leave   $(phase_requests "$LEAVE_AT" "$RECOVER_AT")"
  echo "recover $(phase_requests "$RECOVER_AT" "$END_AT")"
} | tee "$OUT_DIR/requests_summary.txt"
echo "pool after: [$(routing_members)]"
echo "DONE: $OUT_DIR (events.csv, states.log, requests.log, gateway.log, search.log)"
