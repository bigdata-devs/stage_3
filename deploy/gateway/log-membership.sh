#!/bin/sh
# Logs the routing membership consul-template has just rendered, one line per change, so the
# gateway log records when each search instance entered or left the pool.
set -eu
members=$(grep -o 'server [^ ;]*' /etc/nginx/upstreams/search.conf | grep -v '127.0.0.1:9' | cut -d' ' -f2 | tr '\n' ' ')
echo "$(date -u +%Y-%m-%dT%H:%M:%SZ) [GATEWAY] routing membership search_replicas=[${members% }]"
