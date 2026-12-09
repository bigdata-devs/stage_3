#!/usr/bin/env bash
# Starts, stops or inspects this machine's part of a multi-machine cluster (DECISIONS.md #20, #26).
# Every machine runs the same command with its own name; the cluster file says what it runs.
#
#   scripts/node.sh data    <machine> [cluster-file]   start only its MongoDB members (data, rs1)
#   scripts/node.sh init    <machine> [cluster-file]   once, on a data machine: start the replica set
#                                                      (Design B: the three replica sets and the shards)
#   scripts/node.sh up      <machine> [cluster-file]   start this machine's containers
#   scripts/node.sh down    <machine> [cluster-file]   stop and remove them (volumes kept)
#   scripts/node.sh status  <machine> [cluster-file]   containers, Consul members, replica sets, routing;
#                                                     Design B adds shards, zones and index placement
#   scripts/node.sh env     <machine> [cluster-file]   print the resolved settings
#   scripts/node.sh control <machine> [cluster-file] -- <control flags>   (infra or loadgen machine)
#   scripts/node.sh pause   <machine> [cluster-file]   stop only its worker, keep MongoDB, Consul
#                                                      and the sampler; wait until Consul drops it
#   scripts/node.sh resume  <machine> [cluster-file]   start its worker again; wait until every
#                                                      Consul check of the machine passes
#
# A new cluster starts in this order: data on every data machine, init once, then up everywhere,
# infra first. init does nothing if the replica set already exists.
# control also saves its output in dist/control/control-<UTC time>.txt, which scripts/collect.sh
# send takes off the lab with the rest of the run (DECISIONS.md #24), unless CONTROL_SAVE=no
# (scripts/block.sh saves it in the run folder itself).
# pause and resume take a worker out of the cluster and back between the scaling configurations
# of the experiment (DECISIONS.md #28) without touching its MongoDB member; they wait at most
# PAUSE_TIMEOUT_S seconds (default 120).
# The cluster file defaults to $CLUSTER_FILE or deploy/cluster/lab.hosts. Format, one machine per
# line, plus KEY=VALUE lines for cluster-wide settings (MIRROR_URL). DESIGN=a or DESIGN=b loads the
# settings of that design from deploy/design-<x>/design.env, for every key the cluster file does
# not set, and adds its deploy/design-<x>/compose.<kind>.yml overrides when it has them:
#   name  lan_ip  kind(infra|worker|loadgen)  roles(comma list, - for infra and loadgen)  [data] [rs1]
#                         [port=N] [serf=N] [mongo=N] [mongo1=N] [config=N] [mirror=N]
# data marks the machines with a member of the MongoDB replica set; the infra machine is the
# preferred primary. port= (worker HTTP port, default 7000), serf= (Consul gossip port, default 8301)
# and mongo= (MongoDB port, default 27017) only change when two machines of the file share one
# computer, as in deploy/cluster/single-host.hosts.
# loadgen is the sixth lab computer (DECISIONS.md #22), at most one: no cluster service, no data,
# never failed. It serves the book mirror (mirror=, default 8080), runs a Consul client agent, the
# sampler, control and k6 (deploy/compose.loadgen.yml). Without MIRROR_URL in the cluster file,
# the crawlers download from its mirror.
# Design B (MONGO_SHARDED=yes in its design.env, DECISIONS.md #3) runs MongoDB sharded: the data
# machines' replica set is the first shard and each data machine adds a config server (config=,
# default 27019); rs1 marks the members of the second shard, boogle-rs1 (mongo1=, default 27018),
# whose first worker line is its preferred primary; and every machine runs a mongos that its
# processes use (MONGO_URI=mongodb://mongos:27017/?readPreference=primaryPreferred).
# init also puts the shard boogle in the zone postings-lower and boogle-rs1 in postings-upper, which
# every new postings collection uses (MONGO_POSTINGS_SPLIT_TERM, DECISIONS.md #3).
# Works unchanged in Git Bash on Windows and in bash on Linux.
set -euo pipefail
export MSYS_NO_PATHCONV=1

repo="$(cd "$(dirname "$0")/.." && pwd)"

die() { echo "node.sh: $*" >&2; exit 1; }

usage() {
  sed -n '2,/^# Works unchanged/p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

replica_set="boogle"
rs1_replica_set="boogle-rs1"
config_replica_set="boogle-config"

is_sharded() {
  [[ "${MONGO_SHARDED:-no}" == yes ]]
}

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
    [[ "${kind:-}" =~ ^(infra|worker|loadgen)$ ]] || die "$file: machine '$name' has kind '${kind:-}', not infra, worker or loadgen"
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

lines_with() {
  local flag="$1" line name ip kind roles extra
  for line in "${MACHINES[@]}"; do
    read -r name ip kind roles extra <<<"$line"
    if has_flag "$flag" $extra; then echo "$line"; fi
  done
}

data_lines() {
  lines_with data
}

member_address() {
  local key="$1" fallback="$2" name ip kind roles extra
  read -r name ip kind roles extra <<<"$3"
  echo "$ip:$(option_of "$key" "$fallback" $extra)"
}

mongo_member() {
  member_address mongo 27017 "$1"
}

config_db() {
  local line members=""
  while read -r line; do
    [[ -n "$line" ]] && members="${members:+$members,}$(member_address config 27019 "$line")"
  done < <(data_lines)
  echo "$config_replica_set/$members"
}

loadgen_line() {
  local line found=""
  for line in "${MACHINES[@]}"; do
    read -r _ _ kind _ <<<"$line"
    if [[ "$kind" == loadgen ]]; then
      [[ -z "$found" ]] || die "the cluster file has more than one loadgen machine"
      found="$line"
    fi
  done
  echo "$found"
}

check_loadgen() {
  local line name ip kind roles extra
  line="$(loadgen_line)"
  [[ -n "$line" ]] || return 0
  read -r name ip kind roles extra <<<"$line"
  [[ "$roles" == "-" ]] || die "loadgen '$name' runs no cluster service: its roles must be -"
  if has_flag data $extra || has_flag rs1 $extra; then die "loadgen '$name' holds no data: remove data and rs1"; fi
  [[ -n "${MIRROR_URL:-}" ]] || export MIRROR_URL="http://$ip:$(option_of mirror 8080 $extra)"
}

check_sharding() {
  if is_sharded; then
    [[ -n "$(lines_with rs1)" ]] || die "Design B needs machines marked rs1 for the second shard (DECISIONS.md #3)"
  else
    [[ -z "$(lines_with rs1)" ]] || die "rs1 marks a shard member, but MONGO_SHARDED is not yes (DESIGN=b)"
  fi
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
  IS_DATA=no IS_RS1=no
  if has_flag data $extra; then IS_DATA=yes; fi
  if has_flag rs1 $extra; then IS_RS1=yes; fi
  if is_sharded; then
    export MONGO_URI="mongodb://mongos:27017/?readPreference=primaryPreferred" CONFIG_DB="$(config_db)"
    export CONFIG_PORT="$(option_of config 27019 $extra)" MONGO1_PORT="$(option_of mongo1 27018 $extra)"
    export MONGO_RS1_REPLICA_SET="$rs1_replica_set" MONGO_CONFIG_REPLICA_SET="$config_replica_set"
  fi
  export MIRROR_PORT="$(option_of mirror 8080 $extra)"
  [[ "$KIND" != worker || "$ROLES" != "-" ]] || die "worker '$machine' has no roles"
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
  if [[ "$IS_RS1" == yes ]]; then files+=(-f "$design_dir/compose.rs1.yml"); fi
  mkdir -p "$repo/dist/samples"
  (cd "$repo" && docker compose --project-directory . -p "boogle-$NODE" "${files[@]}" "$@")
}

require_data() {
  [[ "$IS_DATA" == yes ]] || die "'$NODE' is not marked data in the cluster file: it has no MongoDB member"
}

member_services() {
  if [[ "$IS_DATA" == yes ]]; then echo mongo; fi
  if [[ "$IS_DATA" == yes ]] && is_sharded; then echo mongo-config; fi
  if [[ "$IS_RS1" == yes ]]; then echo mongo-rs1; fi
}

start_data() {
  local services
  services="$(member_services)"
  [[ -n "$services" ]] || die "'$NODE' is marked neither data nor rs1 in the cluster file: it has no MongoDB member"
  show_env
  compose up -d --wait $services
}

replica_set_config() {
  local set="$1" flag="$2" port_key="$3" port_default="$4" preferred_kind="$5" extra_fields="$6"
  local line kind members="" id=0 priority preferred_given=no
  while read -r line; do
    [[ -n "$line" ]] || continue
    read -r _ _ kind _ <<<"$line"
    priority=1
    if [[ "$kind" == "$preferred_kind" && "$preferred_given" == no ]]; then priority=2 preferred_given=yes; fi
    members="${members:+$members, }{_id: $id, host: '$(member_address "$port_key" "$port_default" "$line")', priority: $priority}"
    id=$((id + 1))
  done < <(lines_with "$flag")
  echo "{_id: '$set'$extra_fields, members: [$members]}"
}

initiate_script() {
  echo "const config = $1;
try { rs.status(); print(config._id + ': replica set already initiated') }
catch (e) { if (e.codeName !== 'NotYetInitialized') throw e; rs.initiate(config); print(config._id + ': replica set initiated: ' + JSON.stringify(config)) }
for (let second = 0; second < 90; second++) {
  const primary = rs.status().members.find(member => member.stateStr === 'PRIMARY');
  if (primary) { print(config._id + ': primary: ' + primary.name); quit(0) }
  sleep(1000);
}
print(config._id + ': no primary after 90 s'); quit(1)"
}

initiate_replica_set() {
  local config="$1" member="$2"
  compose exec -T mongo mongosh "mongodb://$member/?directConnection=true" --quiet --eval "$(initiate_script "$config")"
}

first_member() {
  local flag="$1" port_key="$2" port_default="$3"
  member_address "$port_key" "$port_default" "$(lines_with "$flag" | head -1)"
}

shard_string() {
  local set="$1" flag="$2" port_key="$3" port_default="$4" line members=""
  while read -r line; do
    [[ -n "$line" ]] && members="${members:+$members,}$(member_address "$port_key" "$port_default" "$line")"
  done < <(lines_with "$flag")
  echo "$set/$members"
}

add_shards_script() {
  echo "const shards = ['$(shard_string "$replica_set" data mongo 27017)', '$(shard_string "$rs1_replica_set" rs1 mongo1 27018)'];
const run = command => { const reply = db.adminCommand(command); if (!reply.ok) { printjson(reply); quit(1) } return reply };
const known = run({listShards: 1}).shards.map(shard => shard._id);
for (const shard of shards) {
  const name = shard.split('/')[0];
  if (known.includes(name)) { print(name + ': shard already added'); continue }
  run({addShard: shard, name: name}); print(name + ': shard added: ' + shard);
}
run({addShardToZone: '$replica_set', zone: 'postings-lower'});
run({addShardToZone: '$rs1_replica_set', zone: 'postings-upper'});
print('zones: $replica_set postings-lower, $rs1_replica_set postings-upper');
const database = '${MONGO_DATABASE:-boogle}';
const entry = db.getSiblingDB('config').databases.findOne({_id: database});
if (entry) { print(database + ': primary shard ' + entry.primary) }
else { run({enableSharding: database, primaryShard: '$replica_set'}); print(database + ': sharding enabled, primary shard $replica_set') }
sh.stopBalancer(); print('balancer enabled: ' + sh.getBalancerState())"
}

init_sharded_cluster() {
  initiate_replica_set "$(replica_set_config "$config_replica_set" data config 27019 none ", configsvr: true")" \
    "$(first_member data config 27019)"
  initiate_replica_set "$(replica_set_config "$replica_set" data mongo 27017 infra "")" "$(first_member data mongo 27017)"
  initiate_replica_set "$(replica_set_config "$rs1_replica_set" rs1 mongo1 27018 worker "")" \
    "$(first_member rs1 mongo1 27018)"
  compose up -d --wait mongos
  compose exec -T mongos mongosh --quiet --eval "$(add_shards_script)"
}

init_replica_set() {
  require_data
  if is_sharded; then init_sharded_cluster; return; fi
  compose exec -T mongo mongosh --quiet --eval "$(initiate_script "$(replica_set_config "$replica_set" data mongo 27017 infra "")")"
}

show_member() {
  local service="$1" set="$2"
  echo
  echo "MongoDB replica set ($set):"
  compose exec -T "$service" mongosh --quiet --eval \
    "rs.status().members.forEach(member => print(member.name + ' ' + member.stateStr + ' ' + (member.health === 1 ? 'up' : 'down')))" || true
}

show_replica_set() {
  if [[ "$IS_DATA" == yes ]]; then show_member mongo "$replica_set"; fi
  if [[ "$IS_DATA" == yes ]] && is_sharded; then show_member mongo-config "$config_replica_set"; fi
  if [[ "$IS_RS1" == yes ]]; then show_member mongo-rs1 "$rs1_replica_set"; fi
  return 0
}

show_shards() {
  is_sharded || return 0
  echo
  echo "MongoDB shards (mongos):"
  compose exec -T mongos mongosh --quiet --eval \
    "db.adminCommand({listShards: 1}).shards.forEach(shard => print(shard._id + ' ' + shard.host + ' zones=' + (shard.tags || []).join(',')));
print('balancer: ' + sh.getBalancerState())" || true
  show_index_placement
  show_clocks
}

show_clocks() {
  echo
  echo "Clocks of the shard members against this machine (DECISIONS.md #3, leases depend on them):"
  compose exec -T mongos mongosh --quiet --eval "$(clocks_script)" || true
}

clocks_script() {
  cat <<'JS'
db.adminCommand({listShards: 1}).shards.forEach(shard => {
  shard.host.split('/')[1].split(',').forEach(member => {
    try {
      const admin = new Mongo('mongodb://' + member + '/?directConnection=true').getDB('admin');
      admin.runCommand({ping: 1});
      const sent = Date.now();
      const remote = admin.runCommand({hello: 1}).localTime.getTime();
      const received = Date.now();
      const offset = remote - (sent + received) / 2;
      print(shard._id + ' ' + member + ' offset_ms=' + Math.round(offset) + ' round_trip_ms=' + (received - sent));
    } catch (error) {
      print(shard._id + ' ' + member + ' unreachable: ' + error.message);
    }
  });
});
JS
}

show_index_placement() {
  echo
  echo "Index placement (sharded postings collections):"
  compose exec -T mongos mongosh --quiet --eval "$(index_placement_script)" || true
}

index_placement_script() {
  cat <<'JS'
const bound = value => (value && value._bsontype) ? value._bsontype : value;
const config = db.getSiblingDB('config');
config.collections.find({_id: /^boogle\.postings_v/}).sort({_id: 1}).forEach(collection => {
  print(collection._id + ' key=' + JSON.stringify(collection.key));
  config.chunks.find({uuid: collection.uuid}).sort({min: 1}).forEach(chunk =>
    print('  chunk ' + bound(chunk.min.term) + ' -> ' + bound(chunk.max.term) + ' on ' + chunk.shard));
  const name = collection._id.split('.')[1];
  db.getSiblingDB('boogle').getCollection(name).aggregate([{$collStats: {count: {}}}]).forEach(stats =>
    print('  postings on ' + stats.shard + ': ' + stats.count));
});
JS
}

show_env() {
  echo "machine=$NODE kind=$KIND ip=$NODE_IP roles=$ROLES worker_port=$WORKER_PORT serf_port=$SERF_PORT data=$IS_DATA"
  echo "infra=$INFRA_IP:$INFRA_SERF_PORT mirror=${MIRROR_URL:-<official mirror>} ingestion_url=${INGESTION_URL:-<none>}"
  echo "mongo_uri=$MONGO_URI"
  echo "design=${DESIGN:-<none>} publish_quiet=${PUBLISH_QUIET:-0s (automatic publication off)} publish_max_wait=${PUBLISH_MAX_WAIT:-2m} search_index=${SEARCH_INDEX:-datamart}"
  is_sharded || return 0
  echo "sharded=yes rs1=$IS_RS1 mongo1_port=$MONGO1_PORT config_port=$CONFIG_PORT config_db=$CONFIG_DB"
  echo "postings_split_term=${MONGO_POSTINGS_SPLIT_TERM:-<none>}"
}

show_status() {
  compose ps
  echo
  compose exec -T consul consul members || true
  show_replica_set
  [[ "$KIND" == infra ]] || return 0
  show_shards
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
  [[ "$KIND" == infra || "$KIND" == loadgen ]] || die "control runs on the infra or the loadgen machine"
  [[ "${1:-}" == "--" ]] && shift
  if [[ "${CONTROL_SAVE:-yes}" == no ]]; then
    compose --profile tools run --rm -T control "$@"
    return
  fi
  local saved status=0
  saved="$(control_output_path)"
  mkdir -p "$(dirname "$saved")"
  echo "# scripts/node.sh control $NODE -- $* (started $(date -u +%Y-%m-%dT%H:%M:%SZ))" > "$saved"
  compose --profile tools run --rm -T control "$@" 2>&1 | tee -a "$saved" || status=$?
  echo "node.sh: control output saved to $saved" >&2
  return "$status"
}

agent_json() {
  compose exec -T consul wget -qO- "http://127.0.0.1:8500/v1/agent/$1" 2>/dev/null | tr -d ' \n\r'
}

has_no_services() {
  [[ "$(agent_json services)" == "{}" ]]
}

has_all_checks_passing() {
  local checks
  checks="$(agent_json checks)"
  [[ "$checks" == *'"Status":"passing"'* && "$checks" != *'"Status":"critical"'* && "$checks" != *'"Status":"warning"'* ]]
}

wait_until() {
  local condition="$1" description="$2" deadline
  deadline=$(($(date -u +%s) + ${PAUSE_TIMEOUT_S:-120}))
  until "$condition"; do
    [[ "$(date -u +%s)" -lt "$deadline" ]] || die "$NODE: $description not reached after ${PAUSE_TIMEOUT_S:-120}s"
    sleep 1
  done
  echo "node.sh: $NODE: $description ($(date -u +%Y-%m-%dT%H:%M:%SZ))"
}

pause_worker() {
  [[ "$KIND" == worker ]] || die "pause stops a worker; '$NODE' is $KIND"
  compose stop worker
  wait_until has_no_services "worker stopped and out of Consul"
}

resume_worker() {
  [[ "$KIND" == worker ]] || die "resume starts a worker; '$NODE' is $KIND"
  compose up -d --wait worker
  wait_until has_all_checks_passing "worker back, every Consul check passing"
}

main() {
  [[ $# -ge 2 ]] || usage
  local command="$1" machine="$2"
  shift 2
  local file="${CLUSTER_FILE:-$repo/deploy/cluster/lab.hosts}"
  if [[ $# -gt 0 && "$1" != "--" ]]; then file="$1"; shift; fi
  load_cluster "$file"
  load_design
  check_loadgen
  check_sharding
  resolve_machine "$machine"
  case "$command" in
    data)    warn_if_not_local; start_data ;;
    init)    init_replica_set ;;
    up)      warn_if_not_local; show_env; compose up -d --wait ;;
    down)    compose down ;;
    status)  show_status ;;
    env)     show_env ;;
    control) run_control "$@" ;;
    pause)   pause_worker ;;
    resume)  resume_worker ;;
    *)       usage ;;
  esac
}

main "$@"
