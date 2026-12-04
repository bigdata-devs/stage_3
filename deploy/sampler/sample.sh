#!/bin/sh
# Resource sampler of one computer (DECISIONS.md #28). It runs as the sampler service of
# deploy/compose.worker.yml and deploy/compose.infra.yml, with the host network and the Docker
# socket, and writes into /samples (dist/samples/ of the computer):
#   meta-<NODE>.txt                 once at start: hostname, kernel, CPU model, cores, memory, Docker
#   samples-<NODE>-<UTC minute>.csv every SAMPLE_INTERVAL seconds (default 3), one row for the
#                                   computer (scope host) and one per running container:
#   time,machine,scope,name,cpu_cores,mem_mb,mem_limit_mb,net_rx_mb,net_tx_mb,block_read_mb,block_write_mb,cpu_mhz
# cpu_cores is the CPU in use, in cores (1.0 is one full core): for the computer over the last
# interval, for a container over the window of docker stats. Memory is what is in use now; network
# and disk are cumulative bytes, in MB (10^6), since the container or the computer started, so
# rates come from the difference of two rows. The computer's network adds every interface except
# lo and Docker's own (docker*, br-*, veth*); cpu_mhz is the mean clock of its cores (H13). The
# time is the computer's own UTC clock; scripts/node.sh status shows how far the clocks drift.
# scripts/collect.sh send takes the minutes already closed off the lab.
set -eu

: "${NODE:?NODE names the machine}"
interval="${SAMPLE_INTERVAL:-3}"
out="${SAMPLES_DIR:-/samples}"
header="time,machine,scope,name,cpu_cores,mem_mb,mem_limit_mb,net_rx_mb,net_tx_mb,block_read_mb,block_write_mb,cpu_mhz"

cores() {
  grep -c '^processor' /proc/cpuinfo
}

write_meta() {
  {
    echo "machine $NODE"
    echo "started $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "hostname $(hostname)"
    echo "kernel $(uname -r)"
    echo "cpu_model $(sed -n 's/^model name[[:space:]]*: //p' /proc/cpuinfo | head -1)"
    echo "cpu_cores $(cores)"
    echo "mem_total_mb $(awk '/^MemTotal:/ { printf "%.0f", $2 * 1024 / 1e6 }' /proc/meminfo)"
    echo "docker $(docker version --format '{{.Server.Version}}' 2>/dev/null || echo unknown)"
    echo "sample_interval_s $interval"
  } > "$out/meta-$NODE.txt"
}

cpu_ticks() {
  awk '/^cpu / { print $2 + $3 + $4 + $5 + $6 + $7 + $8 + $9, $5 + $6 }' /proc/stat
}

host_row() {
  awk -v stamp="$1" -v machine="$NODE" -v ncores="$2" -v previous="$3" -v current="$4" '
    BEGIN {
      split(previous, before, " "); split(current, now, " ")
      cpu = ""
      if (previous != "" && now[1] > before[1]) {
        cpu = sprintf("%.3f", (1 - (now[2] - before[2]) / (now[1] - before[1])) * ncores)
      }
    }
    FILENAME == "/proc/meminfo" && /^MemTotal:/ { total = $2 * 1024 }
    FILENAME == "/proc/meminfo" && /^MemAvailable:/ { available = $2 * 1024 }
    FILENAME == "/proc/cpuinfo" && /^cpu MHz/ { mhz += $NF; cpus++ }
    FILENAME == "/proc/net/dev" && FNR > 2 {
      line = $0; name = line; sub(/:.*/, "", name); gsub(/ /, "", name); sub(/^[^:]*:/, "", line)
      if (name == "lo" || name ~ /^(docker|br-|veth)/) next
      split(line, fields, " "); rx += fields[1]; tx += fields[9]
    }
    END {
      printf "%s,%s,host,%s,%s,%.3f,%.3f,%.3f,%.3f,,,%s\n", stamp, machine, machine, cpu, (total - available) / 1e6,
        total / 1e6, rx / 1e6, tx / 1e6, (cpus ? sprintf("%.0f", mhz / cpus) : "")
    }' /proc/meminfo /proc/cpuinfo /proc/net/dev
}

container_rows() {
  docker stats --no-stream --format '{{.Name}};{{.CPUPerc}};{{.MemUsage}};{{.NetIO}};{{.BlockIO}}' |
    awk -F';' -v stamp="$1" -v machine="$NODE" '
      function bytes(value,   amount, unit) {
        amount = value + 0; unit = value; sub(/^[0-9.]+/, "", unit)
        if (unit == "kB") return amount * 1e3
        if (unit == "MB") return amount * 1e6
        if (unit == "GB") return amount * 1e9
        if (unit == "TB") return amount * 1e12
        if (unit == "KiB") return amount * 1024
        if (unit == "MiB") return amount * 1048576
        if (unit == "GiB") return amount * 1073741824
        if (unit == "TiB") return amount * 1099511627776
        return amount
      }
      {
        split($3, memory, " / "); split($4, network, " / "); split($5, disk, " / ")
        printf "%s,%s,container,%s,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,%.3f,\n", stamp, machine, $1, ($2 + 0) / 100,
          bytes(memory[1]) / 1e6, bytes(memory[2]) / 1e6, bytes(network[1]) / 1e6, bytes(network[2]) / 1e6,
          bytes(disk[1]) / 1e6, bytes(disk[2]) / 1e6
      }'
}

uptime_seconds() {
  cut -d' ' -f1 /proc/uptime
}

wait_until() {
  sleep "$(awk -v until="$1" -v now="$(uptime_seconds)" 'BEGIN { left = until - now; printf "%.2f", (left > 0 ? left : 0) }')"
}

umask 0000
mkdir -p "$out"
chmod 0777 "$out"
write_meta
ncores="$(cores)"
previous=""
echo "sampler: machine $NODE, every ${interval}s, $ncores cores, into $out"
while :; do
  started="$(uptime_seconds)"
  stamp="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  file="$out/samples-$NODE-$(printf '%s' "$stamp" | tr -d ':-' | cut -c1-13)Z.csv"
  [ -f "$file" ] || echo "$header" > "$file"
  current="$(cpu_ticks)"
  host_row "$stamp" "$ncores" "$previous" "$current" >> "$file"
  previous="$current"
  container_rows "$stamp" >> "$file" || echo "sampler: docker stats failed at $stamp" >&2
  wait_until "$(awk -v start="$started" -v step="$interval" 'BEGIN { print start + step }')"
done
