#!/bin/sh
# Logs the routing membership consul-template has just rendered, one line per change, so the
# gateway log records when each search instance entered or left the pool, to the millisecond
# (busybox date has no %N, so the clock is read with adjtimex).
set -eu
members=$(grep -o 'server [^ ;]*' /etc/nginx/upstreams/search.conf | grep -v '127.0.0.1:9' | cut -d' ' -f2 | tr '\n' ' ')
clock=$(busybox adjtimex | awk '/time.tv_sec/ {sec = $2} /time.tv_usec/ {usec = $2} END {printf "%d %03d", sec, usec / 1000}')
echo "$(date -u -d "@${clock% *}" +%Y-%m-%dT%H:%M:%S).${clock#* }Z [GATEWAY] routing membership search_replicas=[${members% }]"
