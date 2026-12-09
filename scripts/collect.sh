#!/usr/bin/env bash
# Takes the results of a lab run off the lab machines (DECISIONS.md #24). The laptop cannot open
# connections into the lab network, so each lab machine sends its own files, and the laptop
# receives them in the bundle server (scripts/bundle.sh serve) and accepts them into results/.
#
#   scripts/collect.sh send   <run_id> <machine> [cluster-file]   on each lab machine, after a run
#   scripts/collect.sh accept <run_id>                            on the laptop, once all have sent
#
# send refuses a machine whose IP in the cluster file is not an address of this computer, so a
# machine cannot send under another machine's name and overwrite its files in dist/incoming/
# (COLLECT_ANY_MACHINE=1 skips the check). In a rehearsal every machine has the laptop's IP.
# send gathers into dist/outbox/<run_id>/<machine>/ the docker logs of every container of the
# machine, gzipped as <container>.txt.gz and only from the start of this run's window: the time
# of the machine's last send of another run (dist/log-window-<machine>.txt), so a run does not
# carry the logs of the runs before it and a second send of the same run keeps the same window
# (collect.txt says where it starts); then scripts/node.sh status, collect.txt (run, machine, tag and commit), the files other
# scripts left in this machine's results/<run_id>/ (scripts/trace_discovery.sh), except those of
# another machine: fault-<other>.txt, and the block's files (block.txt, k6-*, control-*) when
# block.txt names another machine, so machines sharing one computer in a rehearsal (RUNBOOK.md,
# "Rehearsing on one computer") each send only their own. On the infra
# and loadgen machines the control outputs scripts/node.sh control saved since the last send, and the resource
# samples (deploy/sampler/sample.sh): the minutes closed since the last send, joined in samples.csv
# and taken out of dist/samples/, and the sampler's sampler-meta.txt. It writes
# SHA256SUMS and uploads every file, SHA256SUMS last, to RESULTS_URL/<run_id>/<machine>/
# (RESULTS_URL from the environment or the cluster file). The local copy stays: if the upload
# fails, run send again, or copy the folder to the laptop's dist/incoming/<run_id>/ (USB stick).
# accept checks every machine folder of dist/incoming/<run_id>/ against its SHA256SUMS and moves
# it to results/<run_id>/<machine>/. It moves nothing if any folder fails the check or already
# exists in results/: a run folder is never overwritten.
# Works unchanged in Git Bash on Windows and in bash on Linux.
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"

die() { echo "collect.sh: $*" >&2; exit 1; }

usage() {
  sed -n '2,/^# Works unchanged/p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

check_name() {
  [[ "$2" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]] || die "invalid $1 '$2': use letters, digits, '.', '_' and '-'"
}

setting_of() {
  sed -n "1s/.* $1=\([^ ]*\).*/\1/p" <<<"$2"
}

local_addresses() {
  if command -v ip >/dev/null 2>&1; then
    ip -4 -o addr show | awk '{ sub("/.*", "", $4); print $4 }'
  elif hostname -I >/dev/null 2>&1; then
    hostname -I | tr ' ' '\n'
  elif command -v ipconfig >/dev/null 2>&1; then
    ipconfig | grep -oE '([0-9]{1,3}\.){3}[0-9]{1,3}'
  fi
  return 0
}

check_machine() {
  local machine="$1" address="$2" addresses
  [[ "${COLLECT_ANY_MACHINE:-0}" != 1 ]] || return 0
  addresses="$(local_addresses)"
  if [[ -z "$addresses" ]]; then
    echo "collect.sh: cannot list this computer's addresses, so '$machine' is not checked" >&2
    return 0
  fi
  grep -qxF "$address" <<<"$addresses" ||
    die "'$machine' is $address in the cluster file, not an address of this computer ($(hostname)): run send with this computer's own machine name (COLLECT_ANY_MACHINE=1 skips this check)"
}

results_url_of() {
  local key value="${RESULTS_URL:-}"
  if [[ -z "$value" ]]; then
    while read -r key _ || [[ -n "${key:-}" ]]; do
      [[ "$key" == RESULTS_URL=* ]] && value="${key#RESULTS_URL=}"
    done < "$1"
  fi
  value="${value%$'\r'}"
  echo "${value%/}"
}

describe_source() {
  if [[ -f "$repo/.bundle/manifest.txt" ]]; then
    grep -E '^(ref|commit|built) ' "$repo/.bundle/manifest.txt"
  elif (cd "$repo" && git rev-parse HEAD) >/dev/null 2>&1; then
    echo "ref $(cd "$repo" && git describe --tags --always --dirty)"
    echo "commit $(cd "$repo" && git rev-parse HEAD)"
  else
    echo "ref unknown"
  fi
}

log_window_file() {
  echo "$repo/dist/log-window-$1.txt"
}

log_window_start() {
  local run_id="$1" machine="$2" file key
  file="$(log_window_file "$machine")"
  [[ -f "$file" ]] || return 0
  key=sent
  [[ "$(awk '$1 == "run" { print $2 }' "$file")" == "$run_id" ]] && key=since
  awk -v key="$key" '$1 == key { print $2 }' "$file"
}

record_log_window() {
  local machine="$1" run_id="$2" since="$3" sent="$4"
  printf 'run %s\nsince %s\nsent %s\n' "$run_id" "$since" "$sent" > "$(log_window_file "$machine")"
}

save_container_logs() {
  local out="$1" machine="$2" since="$3" container
  while read -r container; do
    [[ -n "$container" ]] || continue
    docker logs ${since:+--since "$since"} "$container" 2>&1 | gzip > "$out/$container.txt.gz" ||
      echo "collect.sh: no logs for $container" >&2
  done < <(docker ps -a --filter "label=com.docker.compose.project=boogle-${machine,,}" --format '{{.Names}}')
}

block_machine() {
  local block="$repo/results/$1/block.txt"
  [[ -f "$block" ]] && awk '$1 == "machine" { print $2; exit }' "$block"
  return 0
}

owned_by() {
  local name="$1" machine="$2" block_owner="$3"
  case "$name" in
    fault-*.txt)                 [[ "$name" == "fault-$machine.txt" ]] ;;
    block.txt|k6-*|control-*)    [[ -z "$block_owner" || "$block_owner" == "$machine" ]] ;;
    *)                           return 0 ;;
  esac
}

copy_local_results() {
  local out="$1" run_id="$2" machine="$3" saved name block_owner
  block_owner="$(block_machine "$run_id")"
  for saved in "$repo/results/$run_id"/*; do
    [[ -e "$saved" ]] || continue
    name="${saved##*/}"
    case "$name" in
      collect.txt|status.txt|SHA256SUMS) die "$saved: that name is reserved for the files collect.sh writes" ;;
    esac
    owned_by "$name" "$machine" "$block_owner" || continue
    if [[ -f "$saved" ]]; then cp "$saved" "$out/"; else echo "collect.sh: $saved is not a file and is not sent" >&2; fi
  done
  return 0
}

move_control_outputs() {
  local out="$1" saved
  for saved in "$repo"/dist/control/control-*.txt; do
    [[ -e "$saved" ]] && mv "$saved" "$out/"
  done
  return 0
}

move_closed_samples() {
  local out="$1" machine="$2" cutoff file minute
  cutoff="$(date -u -d '-1 minute' +%Y%m%dT%H%MZ)"
  for file in "$repo/dist/samples/samples-$machine-"*.csv; do
    [[ -e "$file" ]] || continue
    minute="${file##*/samples-"$machine"-}"
    [[ "${minute%.csv}" < "$cutoff" ]] || continue
    if [[ -e "$out/samples.csv" ]]; then tail -n +2 "$file" >> "$out/samples.csv"; else cat "$file" > "$out/samples.csv"; fi
    rm -f "$file"
  done
  [[ ! -e "$repo/dist/samples/meta-$machine.txt" ]] || cp "$repo/dist/samples/meta-$machine.txt" "$out/sampler-meta.txt"
}

listed_files() {
  local folder="$1" file
  for file in "$folder"/*; do
    [[ -f "$file" && "${file##*/}" != SHA256SUMS ]] && echo "${file##*/}"
  done
  return 0
}

write_checksums() {
  local out="$1" names
  mapfile -t names < <(listed_files "$out")
  (cd "$out" && sha256sum "${names[@]}") > "$out/SHA256SUMS"
}

gather() {
  local out="$1" run_id="$2" machine="$3" file="$4" kind="$5" started since
  started="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  since="$(log_window_start "$run_id" "$machine")"
  mkdir -p "$out"
  copy_local_results "$out" "$run_id" "$machine"
  {
    echo "run $run_id"
    echo "machine $machine"
    echo "kind $kind"
    echo "hostname $(hostname)"
    echo "collected $started"
    echo "logs_since ${since:-container start}"
    describe_source
  } > "$out/collect.txt"
  save_container_logs "$out" "$machine" "$since"
  record_log_window "$machine" "$run_id" "$since" "$started"
  "$repo/scripts/node.sh" status "$machine" "$file" > "$out/status.txt" 2>&1 || true
  if [[ "$kind" == infra || "$kind" == loadgen ]]; then move_control_outputs "$out"; fi
  move_closed_samples "$out" "$machine"
  write_checksums "$out"
}

upload() {
  local out="$1" url="$2" names name
  mapfile -t names < <(listed_files "$out")
  for name in "${names[@]}" SHA256SUMS; do
    (cd "$out" && curl -fsS --connect-timeout 5 --retry 2 -T "$name" "$url/$name") >/dev/null || return 1
  done
}

send() {
  local run_id="$1" machine="$2" file="$3" settings kind url out
  check_name run_id "$run_id"
  check_name machine "$machine"
  command -v docker >/dev/null 2>&1 || die "docker is not available on this machine"
  settings="$("$repo/scripts/node.sh" env "$machine" "$file")" || exit 1
  kind="$(setting_of kind "$settings")"
  [[ -n "$kind" ]] || die "cannot tell the kind of machine '$machine' from scripts/node.sh env"
  check_machine "$machine" "$(setting_of ip "$settings")"
  url="$(results_url_of "$file")"
  out="$repo/dist/outbox/$run_id/$machine"
  gather "$out" "$run_id" "$machine" "$file" "$kind"
  echo "collected $(listed_files "$out" | wc -l | tr -d ' ') files in $out"
  if [[ -z "$url" ]]; then
    echo "collect.sh: RESULTS_URL is not set: copy $out to the laptop's dist/incoming/$run_id/" >&2
    return 0
  fi
  upload "$out" "$url/$run_id/$machine" ||
    die "upload to $url failed; the files stay in $out: run send again, or copy them to the laptop's dist/incoming/$run_id/"
  echo "sent to $url/$run_id/$machine/"
}

check_received() {
  local folder="$1" target="$2"
  [[ ! -e "$target" ]] || die "$target already exists: a run folder is never overwritten (send again with another run_id)"
  [[ -f "$folder/SHA256SUMS" ]] || die "$folder has no SHA256SUMS: has its machine finished sending?"
  [[ "$(listed_files "$folder" | sort)" == "$(sed 's/^[0-9a-f]* [ *]//' "$folder/SHA256SUMS" | sort)" ]] ||
    die "$folder has files that SHA256SUMS does not list, or misses some it lists"
  (cd "$folder" && sha256sum --quiet -c SHA256SUMS) || die "$folder does not match its SHA256SUMS"
}

received_machines() {
  local folder
  for folder in "$1"/*/; do
    [[ -d "$folder" ]] && basename "$folder"
  done
  return 0
}

accept() {
  local run_id="$1" incoming results machines machine
  check_name run_id "$run_id"
  incoming="$repo/dist/incoming/$run_id"
  results="$repo/results/$run_id"
  mapfile -t machines < <(received_machines "$incoming")
  [[ ${#machines[@]} -gt 0 ]] || die "nothing received for $run_id in $incoming"
  for machine in "${machines[@]}"; do
    check_received "$incoming/$machine" "$results/$machine"
  done
  mkdir -p "$results"
  for machine in "${machines[@]}"; do
    mv "$incoming/$machine" "$results/$machine"
    echo "accepted $machine: $(listed_files "$results/$machine" | wc -l | tr -d ' ') files, checksums match"
  done
  rmdir "$incoming" 2>/dev/null || true
  echo "results/$run_id is ready: write its README.md, then commit the folder"
}

main() {
  [[ $# -ge 1 ]] || usage
  case "$1" in
    send)   [[ $# -eq 3 || $# -eq 4 ]] || usage; send "$2" "$3" "${4:-${CLUSTER_FILE:-$repo/deploy/cluster/lab.hosts}}" ;;
    accept) [[ $# -eq 2 ]] || usage; accept "$2" ;;
    *)      usage ;;
  esac
}

main "$@"
