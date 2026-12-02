#!/usr/bin/env bash
# Starts, stops or inspects this machine's part of a multi-machine cluster (DECISIONS.md #20, #26).
# Every machine runs the same command with its own name; the cluster file says what it runs.
#
#   scripts/node.sh data    <machine> [cluster-file]   start only its MongoDB member (data machines)
#   scripts/node.sh init    <machine> [cluster-file]   once, on a data machine: start the replica set
#   scripts/node.sh up      <machine> [cluster-file]   start this machine's containers
#   scripts/node.sh down    <machine> [cluster-file]   stop and remove them (volumes kept)
#   scripts/node.sh status  <machine> [cluster-file]   containers, Consul members, replica set, routing
#   scripts/node.sh env     <machine> [cluster-file]   print the resolved settings
#   scripts/node.sh control <machine> [cluster-file] -- <control flags>   (infra machine only)
#
# A new cluster starts in this order: data on every data machine, init once, then up everywhere,
# infra first. init does nothing if the replica set already exists.
# control also saves its output in dist/control/control-<UTC time>.txt, which scripts/collect.sh
# send takes off the lab with the rest of the run (DECISIONS.md #24).
# The cluster file defaults to $CLUSTER_FILE or deploy/cluster/lab.hosts. Format, one machine per
# line, plus KEY=VALUE lines for cluster-wide settings (MIRROR_URL). DESIGN=a or DESIGN=b loads the
# settings of that design from deploy/design-<x>/design.env, for every key the cluster file does
# not set, and adds its deploy/design-<x>/compose.<kind>.yml overrides when it has them:
#   name  lan_ip  kind(infra|worker)  roles(comma list, - for infra)  [data] [port=N] [serf=N] [mongo=N]
# data marks the machines with a member of the MongoDB replica set; the infra machine is the
# preferred primary. port= (worker HTTP port, default 7000), serf= (Consul gossip port, default 8301)
# and mongo= (MongoDB port, default 27017) only change when two machines of the file share one
# computer, as in deploy/cluster/single-host.hosts.
# Works unchanged in Git Bash on Windows and in bash on Linux.
set -euo pipefail
export MSYS_NO_PATHCONV=1

repo="$(cd "$(dirname "$0")/.." && pwd)"

die() { echo "node.sh: $*" >&2; exit 1; }

usage() {
  sed -n '2,27p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

replica_set="boogle"

is_ipv4() {
  [[ "$1" =~ ^([0-9]{1,3}\.){3}[0-9]{1,3}$ ]]
}

option_of() {
  local key="$1" fallback="$2"; shift 2
  local option
  for option in "$@"; do
    [[ "$option" == "$key="* ]] && { echo "${option#*=}"; return; }
  done
  echo "$fallback"
}

load_cluster() {
  local file="$1" name ip kind roles extra
  [[ -f "$file" ]] || die "cluster file not found: $file"
  MACHINES=()
  while read -r name ip kind roles extra || [[ -n "${name:-}" ]]; do
    [[ -z "${name:-}" || "$name" == \#* ]] && continue
    if [[ "$name" == *=* && -z "${ip:-}" ]]; then
      export "${name?}"
      continue
    fi
    is_ipv4 "${ip:-}" || die "$file: machine '$name' has no valid LAN IP: '${ip:-}'"
    [[ "${kind:-}" == infra || "${kind:-}" == worker ]] || die "$file: machine '$name' has kind '${kind:-}', not infra or worker"
    MACHINES+=("$name $ip $kind ${roles:--} ${extra:-}")
  done < "$file"
}

load_design() {
  [[ -n "${DESIGN:-}" ]] || return 0
  local file="$repo/deploy/design-$DESIGN/design.env" line key
  [[ -f "$file" ]] || die "DESIGN=$DESIGN, but $file does not exist"
  while IFS= read -r line || [[ -n "$line" ]]; do
    [[ -z "$line" || "$line" == \#* ]] && continue
    key="${line%%=*}"
    if [[ -z "${!key+set}" ]]; then export "${line?}"; fi
  done < "$file"
}

has_flag() {
  local flag="$1" option; shift
  for option in "$@"; do
    [[ "$option" == "$flag" ]] && return 0
  done
  return 1
}

data_lines() {
  local line name ip kind roles extra
  for line in "${MACHINES[@]}"; do
    read -r name ip kind roles extra <<<"$line"
    if has_flag data $extra; then echo "$line"; fi
  done
}

mongo_member() {
  local name ip kind roles extra
  read -r name ip kind roles extra <<<"$1"
  echo "$ip:$(option_of mongo 27017 $extra)"
}

mongo_uri() {
  local line members=""
  while read -r line; do
    [[ -n "$line" ]] && members="${members:+$members,}$(mongo_member "$line")"
  done < <(data_lines)
  [[ -n "$members" ]] || die "the cluster file marks no machine as data (DECISIONS.md #26)"
  echo "mongodb://$members/?replicaSet=$replica_set"
}

machine_line() {
  local wanted="$1" line
  for line in "${MACHINES[@]}"; do
    [[ "${line%% *}" == "$wanted" ]] && { echo "$line"; return; }
  done
  return 1
}

infra_line() {
  local line found=""
  for line in "${MACHINES[@]}"; do
    read -r _ _ kind _ <<<"$line"
    if [[ "$kind" == infra ]]; then
      [[ -z "$found" ]] || die "the cluster file has more than one infra machine"
      found="$line"
    fi
  done
  [[ -n "$found" ]] || die "the cluster file has no infra machine"
  echo "$found"
}

first_ingestion_url() {
  local line name ip kind roles extra
  for line in "${MACHINES[@]}"; do
    read -r name ip kind roles extra <<<"$line"
    if [[ "$kind" == worker && ",$roles," == *",ingestion,"* ]]; then
      echo "http://$ip:$(option_of port 7000 $extra)"
      return
    fi
  done
}

resolve_machine() {
  local machine="$1" line name ip roles extra infra_ip infra_extra
  line="$(machine_line "$machine")" || die "machine '$machine' is not in the cluster file"
  read -r name ip KIND roles extra <<<"$line"
  read -r _ infra_ip _ _ infra_extra <<<"$(infra_line)"
  export NODE="$name" NODE_IP="$ip" ROLES="$roles"
  export WORKER_PORT="$(option_of port 7000 $extra)" SERF_PORT="$(option_of serf 8301 $extra)"
  export INFRA_IP="$infra_ip" INFRA_SERF_PORT="$(option_of serf 8301 $infra_extra)"
  export INGESTION_URL="$(first_ingestion_url)"
  MONGO_URI="$(mongo_uri)" || exit 1
  export MONGO_URI MONGO_PORT="$(option_of mongo 27017 $extra)" MONGO_REPLICA_SET="$replica_set"
  IS_DATA=no
  if has_flag data $extra; then IS_DATA=yes; fi
  [[ "$KIND" == infra || "$ROLES" != "-" ]] || die "worker '$machine' has no roles"
}

warn_if_not_local() {
  local addresses
  if command -v ip >/dev/null 2>&1; then
    addresses="$(ip -4 -o addr show 2>/dev/null || true)"
  else
    addresses="$(ipconfig 2>/dev/null || true)"
  fi
  [[ "$addresses" == *"$NODE_IP"* ]] && return
  echo "node.sh: warning: $NODE_IP is not an address of this computer; is '$NODE' the right machine?" >&2
}

compose() {
  local files=(-f "deploy/compose.$KIND.yml") design_dir="deploy/design-${DESIGN:-none}" base
  if [[ "$IS_DATA" == yes ]]; then files+=(-f deploy/compose.data.yml); fi
  for base in "${files[@]}"; do
    [[ "$base" == -f ]] && continue
    if [[ -f "$repo/$design_dir/${base#deploy/}" ]]; then files+=(-f "$design_dir/${base#deploy/}"); fi
  done
  (cd "$repo" && docker compose --project-directory . -p "boogle-$NODE" "${files[@]}" "$@")
}

require_data() {
  [[ "$IS_DATA" == yes ]] || die "'$NODE' is not marked data in the cluster file: it has no MongoDB member"
}

start_data() {
  require_data
  show_env
  compose up -d --wait mongo
}

replica_set_config() {
  local line kind members="" id=0 priority
  while read -r line; do
    [[ -n "$line" ]] || continue
    read -r _ _ kind _ <<<"$line"
    priority=1
    if [[ "$kind" == infra ]]; then priority=2; fi
    members="${members:+$members, }{_id: $id, host: '$(mongo_member "$line")', priority: $priority}"
    id=$((id + 1))
  done < <(data_lines)
  echo "{_id: '$replica_set', members: [$members]}"
}

init_replica_set() {
  require_data
  local script
  script="const config = $(replica_set_config);
try { rs.status(); print('replica set already initiated') }
catch (e) { if (e.codeName !== 'NotYetInitialized') throw e; rs.initiate(config); print('replica set initiated: ' + JSON.stringify(config)) }
for (let second = 0; second < 90; second++) {
  const primary = rs.status().members.find(member => member.stateStr === 'PRIMARY');
  if (primary) { print('primary: ' + primary.name); quit(0) }
  sleep(1000);
}
print('no primary after 90 s'); quit(1)"
  compose exec -T mongo mongosh --quiet --eval "$script"
}

show_replica_set() {
  [[ "$IS_DATA" == yes ]] || return 0
  echo
  echo "MongoDB replica set ($replica_set):"
  compose exec -T mongo mongosh --quiet --eval \
    "rs.status().members.forEach(member => print(member.name + ' ' + member.stateStr + ' ' + (member.health === 1 ? 'up' : 'down')))" || true
}

show_env() {
  echo "machine=$NODE kind=$KIND ip=$NODE_IP roles=$ROLES worker_port=$WORKER_PORT serf_port=$SERF_PORT data=$IS_DATA"
  echo "infra=$INFRA_IP:$INFRA_SERF_PORT mirror=${MIRROR_URL:-<official mirror>} ingestion_url=${INGESTION_URL:-<none>}"
  echo "mongo_uri=$MONGO_URI"
  echo "design=${DESIGN:-<none>} publish_quiet=${PUBLISH_QUIET:-0s (automatic publication off)} publish_max_wait=${PUBLISH_MAX_WAIT:-2m} search_index=${SEARCH_INDEX:-datamart}"
}

show_status() {
  compose ps
  echo
  compose exec -T consul consul members || true
  show_replica_set
  [[ "$KIND" == infra ]] || return 0
  echo
  echo "Search routing pool (gateway):"
  compose exec -T nginx wget -qO- http://127.0.0.1:8081/routing || true
}

control_output_path() {
  local stamp path suffix=1
  stamp="$(date -u +%Y%m%dT%H%M%SZ)"
  path="$repo/dist/control/control-$stamp.txt"
  while [[ -e "$path" ]]; do
    suffix=$((suffix + 1))
    path="$repo/dist/control/control-$stamp-$suffix.txt"
  done
  echo "$path"
}

run_control() {
  [[ "$KIND" == infra ]] || die "control runs on the infra machine"
  [[ "${1:-}" == "--" ]] && shift
  local saved status=0
  saved="$(control_output_path)"
  mkdir -p "$(dirname "$saved")"
  echo "# scripts/node.sh control $NODE -- $* (started $(date -u +%Y-%m-%dT%H:%M:%SZ))" > "$saved"
  compose --profile tools run --rm -T control "$@" 2>&1 | tee -a "$saved" || status=$?
  echo "node.sh: control output saved to $saved" >&2
  return "$status"
}

main() {
  [[ $# -ge 2 ]] || usage
  local command="$1" machine="$2"
  shift 2
  local file="${CLUSTER_FILE:-$repo/deploy/cluster/lab.hosts}"
  if [[ $# -gt 0 && "$1" != "--" ]]; then file="$1"; shift; fi
  load_cluster "$file"
  load_design
  resolve_machine "$machine"
  case "$command" in
    data)    warn_if_not_local; start_data ;;
    init)    init_replica_set ;;
    up)      warn_if_not_local; show_env; compose up -d --wait ;;
    down)    compose down ;;
    status)  show_status ;;
    env)     show_env ;;
    control) run_control "$@" ;;
    *)       usage ;;
  esac
}

main "$@"
