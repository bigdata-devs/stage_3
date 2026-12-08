#!/usr/bin/env bash
# Live view of the search gateway for the demonstration video (statement §7.1): one line per second
# with how many requests each search instance served and how many did not answer 200, plus every
# change of the routing pool. It only reads the gateway's log (deploy/gateway/nginx.conf, format
# "gateway"), so it adds no request to a measured block.
#
#   scripts/watch_gateway.sh [infra-machine]     (on the infra machine; default pc-1427)
#
# Example output while pc-1424 fails:
#   11:35:20  pc-1415=212  pc-1416=208  pc-1423=215  pc-1424=209  errors=0
#   >>> 2026-12-07T11:35:21Z [GATEWAY] routing membership search_replicas=[...]
#   11:35:21  pc-1415=281  pc-1416=279  pc-1423=284  errors=0
# Stop it with Ctrl+C.
set -euo pipefail

machine="${1:-pc-1427}"
container="boogle-$machine-nginx-1"

docker inspect "$container" >/dev/null 2>&1 || { echo "watch_gateway.sh: no container $container on this machine" >&2; exit 1; }

docker logs -f --since 1s "$container" 2>&1 | gawk '
BEGIN { PROCINFO["sorted_in"] = "@ind_str_asc" }
/routing membership/ { print ">>> " $0; fflush(); next }
/served_by=/ {
  second = substr($1, 12, 8)
  if (second != last && last != "") {
    line = last
    for (node in served) line = line "  " node "=" served[node]
    print line "  errors=" errors + 0
    fflush()
    delete served
    errors = 0
  }
  last = second
  match($0, /served_by=[^ ]+/)
  served[substr($0, RSTART + 10, RLENGTH - 10)]++
  if ($6 != 200) errors++
}'
