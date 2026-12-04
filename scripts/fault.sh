#!/usr/bin/env bash
# Induces the node failures of the experiment and records them (DECISIONS.md #28, point 6). A
# person at each machine to fail runs it there, so the faults never depend on SSH:
#
#   scripts/fault.sh kill    <run_id> <machine> [--at HH:MM:SS]   stop the machine abruptly
#   scripts/fault.sh restore <run_id> <machine> [--at HH:MM:SS]   start it again and wait until healthy
#
# kill sends SIGKILL (docker kill) to every running container of the machine's compose project,
# boogle-<machine> (scripts/node.sh up), except the resource sampler, which keeps measuring the
# machine during the fault. It refuses the load generator, the machine with the book mirror, which
# is never failed (DECISIONS.md #22). Half-done tasks are not released: their leases must expire and
# another worker must take them over. With --at, kill and restore wait for that UTC second of today first,
# so the people at two or three machines fail them and bring them back at the same time (F2, F3;
# scripts/block.sh prints both commands with their seconds); scripts/node.sh status shows how far
# the clocks drift. Docker does not restart a killed container, whatever its restart policy.
# restore starts the containers that kill stopped, the same thing scripts/node.sh up does when the
# configuration has not changed, and waits until each one runs and passes its healthcheck, at most
# RESTORE_TIMEOUT_S seconds (default 180). If the machine was rebooted instead, use
# scripts/node.sh up.
# Both append their times, UTC to the millisecond, the containers and the outcome to
# results/<run_id>/fault-<machine>.txt, which scripts/collect.sh send takes off the lab.
# Works unchanged in Git Bash on Windows and in bash on Linux.
set -euo pipefail
export MSYS_NO_PATHCONV=1

repo="$(cd "$(dirname "$0")/.." && pwd)"
restore_timeout_s="${RESTORE_TIMEOUT_S:-180}"

die() { echo "fault.sh: $*" >&2; exit 1; }

usage() {
  sed -n '2,/^# Works unchanged/p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

check_name() {
  [[ "$2" =~ ^[A-Za-z0-9][A-Za-z0-9._-]*$ ]] || die "invalid $1 '$2': use letters, digits, '.', '_' and '-'"
}

now() {
  date -u +%Y-%m-%dT%H:%M:%S.%3NZ
}

record() {
  echo "$1 $2" | tee -a "$events"
}

project_containers() {
  docker ps --filter "label=com.docker.compose.project=boogle-${machine,,}" \
    --format '{{.Names}} {{.Label "com.docker.compose.service"}}'
}

containers_to_kill() {
  local name service
  while read -r name service; do
    [[ -n "$name" && "$service" != sampler ]] && echo "$name"
  done < <(project_containers)
  return 0
}

wait_for_second() {
  local action="$1" wanted="$2" target
  [[ "$wanted" =~ ^[0-2][0-9]:[0-5][0-9]:[0-5][0-9]$ ]] || die "--at wants HH:MM:SS (UTC), got '$wanted'"
  target="$(date -u -d "today $wanted" +%s)" || die "cannot read --at $wanted"
  [[ "$target" -gt "$(date -u +%s)" ]] || die "--at $wanted UTC has already passed (now $(date -u +%H:%M:%S))"
  record "planned_${action}_at" "$(date -u -d "@$target" +%Y-%m-%dT%H:%M:%S.000Z)"
  echo "fault.sh: ${action} of ${machine} at $wanted UTC" >&2
  sleep "$(seconds_until "$target")"
}

seconds_until() {
  awk -v target="$1" -v now="$(date -u +%s.%N)" 'BEGIN { left = target - now; printf "%.3f", (left > 0 ? left : 0) }'
}

is_load_generator() {
  project_containers | awk '$2 == "mirror" { found = 1 } END { exit !found }'
}

kill_machine() {
  local victims=() started finished
  mapfile -t victims < <(containers_to_kill)
  [[ ${#victims[@]} -gt 0 ]] || die "no running container of project boogle-${machine,,} on this computer; is '$machine' the right machine?"
  [[ -z "$at" ]] || wait_for_second kill "$at"
  started="$(now)"
  docker kill "${victims[@]}" >/dev/null
  finished="$(now)"
  record action kill
  record kill_started_at "$started"
  record kill_finished_at "$finished"
  record killed "$(IFS=,; echo "${victims[*]}")"
  record kept "$(project_containers | awk '$2 == "sampler" { print $1 }' | paste -sd, -)"
}

killed_containers() {
  local line
  line="$(grep '^killed ' "$events" 2>/dev/null | tail -1)" || die "no kill of '$machine' recorded in $events"
  tr ',' '\n' <<<"${line#killed }"
}

container_ready() {
  local state
  state="$(docker inspect -f '{{.State.Status}} {{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$1")"
  [[ "$state" == "running healthy" || "$state" == "running none" ]]
}

all_ready() {
  local container
  for container in "$@"; do
    container_ready "$container" || return 1
  done
}

restore_machine() {
  local victims=() started deadline
  mapfile -t victims < <(killed_containers)
  [[ -z "$at" ]] || wait_for_second restore "$at"
  record action restore
  record restore_started_at "$(now)"
  started="$(date -u +%s)"
  deadline=$((started + restore_timeout_s))
  docker start "${victims[@]}" >/dev/null
  until all_ready "${victims[@]}"; do
    if [[ "$(date -u +%s)" -ge "$deadline" ]]; then
      record restore_failed_at "$(now)"
      die "not every container of '$machine' is running and healthy after ${restore_timeout_s}s"
    fi
    sleep 0.5
  done
  record healthy_at "$(now)"
  record restored "$(IFS=,; echo "${victims[*]}")"
}

main() {
  [[ $# -ge 3 ]] || usage
  local command="$1" run_id="$2"
  machine="$3"
  shift 3
  at=""
  if [[ $# -eq 2 && "$1" == --at ]]; then at="$2"; shift 2; fi
  [[ $# -eq 0 ]] || usage
  check_name run_id "$run_id"
  check_name machine "$machine"
  command -v docker >/dev/null 2>&1 || die "docker is not available on this computer"
  ! is_load_generator || die "'$machine' is the load generator, which is never failed (DECISIONS.md #22)"
  mkdir -p "$repo/results/$run_id"
  events="$repo/results/$run_id/fault-$machine.txt"
  [[ -e "$events" ]] || printf 'run %s\nmachine %s\nhostname %s\nsignal SIGKILL\n' "$run_id" "$machine" "$(hostname)" > "$events"
  case "$command" in
    kill)    kill_machine ;;
    restore) restore_machine ;;
    *)       usage ;;
  esac
}

main "$@"
