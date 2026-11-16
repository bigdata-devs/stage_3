#!/usr/bin/env bash
# Describes this machine for docs/cluster/inventory.md (DECISIONS.md #21). Needs no Docker, so it
# runs right after `bash fetch.sh <bundle> none`:
#   scripts/lab_inventory.sh
# Prints the details, then one Markdown row for the inventory table, ready to copy.
set -uo pipefail

lan_ips() {
  if command -v ip >/dev/null 2>&1; then
    ip -4 -o addr show scope global 2>/dev/null | awk '{print $4}' | cut -d/ -f1 | paste -sd' ' -
  else
    ipconfig 2>/dev/null | grep -a 'IPv4' | sed 's/.*: //' | tr -d '\r' | paste -sd' ' -
  fi
}

cpu_model() {
  grep -m1 'model name' /proc/cpuinfo 2>/dev/null | cut -d: -f2 | sed 's/^ *//;s/  */ /g'
}

ram_gib() {
  awk '/MemTotal/ {printf "%.1f GiB", $2 / 1048576}' /proc/meminfo 2>/dev/null
}

free_disk() {
  df -h "${1:-/}" 2>/dev/null | awk 'NR == 2 {print $4}'
}

os_name() {
  if [[ -f /etc/os-release ]]; then
    (. /etc/os-release && echo "$PRETTY_NAME")
  else
    uname -sr
  fi
}

docker_version() {
  command -v docker >/dev/null 2>&1 || { echo "missing"; return; }
  local server
  server="$(docker version --format '{{.Server.Version}}' 2>/dev/null | tr -d '[:space:]')"
  echo "${server:-client only, no daemon access}"
}

compose_version() {
  docker compose version --short 2>/dev/null || echo "missing"
}

docker_without_sudo() {
  docker info >/dev/null 2>&1 && echo "yes" || echo "no"
}

main() {
  local name ips cpu cores ram disk os docker compose nosudo
  name="$(hostname)"; ips="$(lan_ips)"; cpu="$(cpu_model)"; cores="$(nproc 2>/dev/null)"
  ram="$(ram_gib)"; disk="$(free_disk /)"; os="$(os_name)"
  docker="$(docker_version)"; compose="$(compose_version)"; nosudo="$(docker_without_sudo)"
  printf '%-22s %s\n' "hostname" "$name" "LAN IPv4" "${ips:-?}" "CPU" "${cpu:-?}" \
    "cores" "${cores:-?}" "RAM" "${ram:-?}" "free disk on /" "${disk:-?}" "architecture" "$(uname -m)" \
    "OS" "$os" "docker" "$docker" "docker compose" "$compose" "docker without sudo" "$nosudo"
  echo
  echo "| $name | ${ips:-?} | ${cpu:-?} | ${cores:-?} | ${ram:-?} | ${disk:-?} | $(uname -m) | $os | $docker | $compose | $nosudo |"
}

main
