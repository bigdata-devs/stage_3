#!/usr/bin/env bash
# Checks from this computer that every machine of a cluster file is reachable on the TCP ports the
# cluster uses (DECISIONS.md #20). Run it on each machine, before and after scripts/node.sh up:
#   scripts/net_check.sh [cluster-file]
# Each port is reported as
#   open     something listens: the network and the firewall let it through
#   refused  the machine answered but nothing listens yet: the network works
#   timeout  no answer in 5 s (Windows itself takes ~2 s to report a refusal): wrong IP, a
#            firewall (Windows: see RUNBOOK.md) or a network that isolates devices (eduroam)
# Consul's gossip also needs UDP on the serf port, which this check cannot probe; scripts/node.sh
# status lists the machines Consul sees alive, which proves it.
set -uo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
file="${1:-${CLUSTER_FILE:-$repo/deploy/cluster/lab.hosts}}"
[[ -f "$file" ]] || { echo "net_check.sh: cluster file not found: $file" >&2; exit 1; }

option_of() {
  local key="$1" fallback="$2"; shift 2
  local option
  for option in "$@"; do
    [[ "$option" == "$key="* ]] && { echo "${option#*=}"; return; }
  done
  echo "$fallback"
}

ports_of() {
  local kind="$1"; shift
  local serf option
  serf="$(option_of serf 8301 "$@")"
  if [[ "$kind" == infra ]]; then
    echo "consul-rpc:8300 consul-gossip:$serf garage:3900 gateway:7003"
  elif [[ "$kind" == loadgen ]]; then
    echo "mirror:$(option_of mirror 8080 "$@") consul-gossip:$serf"
  else
    echo "worker:$(option_of port 7000 "$@") consul-gossip:$serf"
  fi
  for option in "$@"; do
    [[ "$option" == data ]] && echo "mongo:$(option_of mongo 27017 "$@")"
    [[ "$option" == data && "$design" == b ]] && echo "mongo-config:$(option_of config 27019 "$@")"
    [[ "$option" == rs1 ]] && echo "mongo-rs1:$(option_of mongo1 27018 "$@")"
  done
  return 0
}

design="$(sed -n 's/^DESIGN=\([a-z]*\).*/\1/p' "$file" | tail -1)"

probe() {
  local ip="$1" port="$2"
  timeout 5 bash -c "exec 3<>/dev/tcp/$ip/$port" 2>/dev/null
  case $? in
    0)   echo open ;;
    124) echo timeout ;;
    *)   echo refused ;;
  esac
}

failures=0
printf '%-12s %-16s %-19s %s\n' MACHINE IP PORT RESULT
while read -r name ip kind roles extra || [[ -n "${name:-}" ]]; do
  [[ -z "${name:-}" || "$name" == \#* || "$name" == *=* ]] && continue
  for entry in $(ports_of "$kind" ${extra:-}); do
    result="$(probe "$ip" "${entry#*:}")"
    [[ "$result" == timeout ]] && failures=$((failures + 1))
    printf '%-12s %-16s %-19s %s\n' "$name" "$ip" "$entry" "$result"
  done
done < "$file"

if [[ $failures -gt 0 ]]; then
  echo "net_check.sh: $failures port(s) did not answer" >&2
  exit 1
fi
