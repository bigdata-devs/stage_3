#!/usr/bin/env bash
# Builds and serves the lab bundle (DECISIONS.md #21): everything an empty lab machine needs to run
# its part of the cluster, made from one git ref on the load-generator laptop.
#
#   scripts/bundle.sh build <ref>    build dist/<ref>/ from that ref (a lab-YYYY-MM-DD tag in the lab)
#   scripts/bundle.sh hosts <ref>    copy the lab cluster files (deploy/cluster/lab*.hosts) into dist/<ref>/
#   scripts/bundle.sh serve <ref>    serve dist/<ref>/ over HTTP on BUNDLE_PORT (default 8090)
#   scripts/bundle.sh stop           stop serving
#
# dist/<ref>/ holds source.tar.gz (git archive of the ref), one images/<name>.tar.gz per image,
# mirror.tar.gz (the book mirror, corpus/mirror, for the loadgen machine, DECISIONS.md #22),
# fetch.sh (the only command a lab machine runs) and manifest.txt: the commit, and the kinds of
# machine that need each file with its SHA-256. The mirror is checked first against the ref's
# corpus/manifest.csv (corpus verify, in the corpus image): an incomplete mirror stops the build.
# The images are built from the archived source, never from the working tree, so the bundle is
# exactly the ref. Copy dist/<ref>/ to a USB stick as the fallback when the network between the
# laptop and the lab fails.
# While serving, the same server receives the results the lab machines send with
# scripts/collect.sh send (PUT under /upload/) into dist/incoming/ (DECISIONS.md #24).
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
port="${BUNDLE_PORT:-8090}"
platform="linux/amd64"
server="boogle-bundle"

THIRD_PARTY_IMAGES=(
  "data,loadgen mongo mongo:7"
  "infra garage dxflrs/garage:v2.5.0"
  "infra,worker,loadgen consul hashicorp/consul:2.0.4"
  "infra,worker,loadgen sampler docker:29-cli"
  "loadgen k6 grafana/k6:2.4.0"
)

die() { echo "bundle.sh: $*" >&2; exit 1; }

usage() {
  sed -n '2,/^# scripts\/collect.sh send/p' "$0" | sed 's/^# \{0,1\}//'
  exit 2
}

dist_of() {
  case "$1" in
    incoming|outbox|control|samples) die "'$1' is reserved in dist/ for collected results (DECISIONS.md #24)" ;;
  esac
  echo "$repo/dist/${1//\//-}"
}

host_path() {
  if pwd -W >/dev/null 2>&1; then (cd "$1" && pwd -W); else echo "$1"; fi
}

checksum() {
  sha256sum "$1" | cut -d' ' -f1
}

build_own_images() {
  local source="$1"
  docker build --platform "$platform" --build-arg SERVICE=worker -t boogle-engine/worker:latest "$source"
  docker build --platform "$platform" --build-arg SERVICE=control -t boogle-engine/control:latest "$source"
  docker build --platform "$platform" --build-arg SERVICE=corpus -t boogle-engine/corpus:latest "$source"
  docker build --platform "$platform" -t boogle-engine/gateway:latest "$source/deploy/gateway"
}

all_images() {
  printf '%s\n' "worker worker boogle-engine/worker:latest" \
    "infra,loadgen control boogle-engine/control:latest" \
    "loadgen corpus boogle-engine/corpus:latest" \
    "infra gateway boogle-engine/gateway:latest" \
    "${THIRD_PARTY_IMAGES[@]}"
}

save_images() {
  local dist="$1" kinds name image
  mkdir -p "$dist/images"
  while read -r kinds name image; do
    docker image inspect "$image" >/dev/null 2>&1 || docker pull --platform "$platform" "$image"
    echo "saving $image"
    docker save --platform "$platform" "$image" | gzip -1 > "$dist/images/$name.tar.gz"
    echo "image $kinds images/$name.tar.gz $image $(checksum "$dist/images/$name.tar.gz")" >> "$dist/manifest.txt"
  done < <(all_images)
}

build() {
  local ref="$1" commit dist
  commit="$(git -C "$repo" rev-parse --verify "$ref^{commit}")" || die "unknown git ref: $ref"
  dist="$(dist_of "$ref")"
  rm -rf "$dist"
  mkdir -p "$dist"
  git -C "$repo" archive --format=tar.gz --prefix=boogle/ -o "$dist/source.tar.gz" "$commit"
  build_dir="$(mktemp -d)"
  trap 'rm -rf "$build_dir"' EXIT
  tar -xzf "$dist/source.tar.gz" -C "$build_dir"
  build_own_images "$build_dir/boogle"
  {
    echo "ref $ref"
    echo "commit $commit"
    echo "built $(date -u +%Y-%m-%dT%H:%M:%SZ)"
    echo "source none,infra,worker,loadgen source.tar.gz $(checksum "$dist/source.tar.gz")"
  } > "$dist/manifest.txt"
  save_images "$dist"
  pack_mirror "$dist" "$build_dir/boogle/corpus"
  cp "$repo/scripts/fetch.sh" "$dist/fetch.sh"
  publish_hosts "$dist"
  echo "bundle ready: $dist ($(du -sh "$dist" | cut -f1)), commit $commit"
}

verify_mirror() {
  local manifest_dir="$1"
  [[ -d "$repo/corpus/mirror" ]] || die "no book mirror in corpus/mirror: run go run ./cmd/corpus fetch first"
  echo "checking the book mirror against the ref's corpus/manifest.csv"
  MSYS_NO_PATHCONV=1 docker run --rm --platform "$platform" \
    -v "$(host_path "$repo/corpus/mirror"):/mirror:ro" -v "$(host_path "$manifest_dir"):/manifest:ro" \
    boogle-engine/corpus:latest verify -mirror /mirror -manifest /manifest/manifest.csv ||
    die "the book mirror does not match the ref's manifest: fix corpus/mirror (corpus fetch) and build again"
}

pack_mirror() {
  local dist="$1" manifest_dir="$2"
  verify_mirror "$manifest_dir"
  echo "packing the book mirror"
  tar -czf "$dist/mirror.tar.gz" -C "$repo/corpus" mirror
  echo "mirror loadgen mirror.tar.gz $(checksum "$dist/mirror.tar.gz")" >> "$dist/manifest.txt"
}

publish_hosts() {
  local dist="$1" file
  : > "$dist/hosts.txt"
  for file in "$repo"/deploy/cluster/lab*.hosts; do
    [[ -f "$file" ]] || continue
    cp "$file" "$dist/$(basename "$file")"
    basename "$file" >> "$dist/hosts.txt"
  done
}

copy_hosts() {
  local dist
  dist="$(dist_of "$1")"
  [[ -d "$dist" ]] || die "no bundle for $1: run scripts/bundle.sh build $1"
  publish_hosts "$dist"
  [[ -s "$dist/hosts.txt" ]] || die "no deploy/cluster/lab*.hosts to copy"
  echo "copied $(paste -sd' ' "$dist/hosts.txt"): every machine picks them up by running fetch.sh again"
}

serve() {
  local dist incoming="$repo/dist/incoming"
  dist="$(dist_of "$1")"
  [[ -f "$dist/manifest.txt" ]] || die "no bundle for $1: run scripts/bundle.sh build $1"
  mkdir -p "$incoming"
  chmod 0777 "$incoming"
  docker rm -f "$server" >/dev/null 2>&1 || true
  MSYS_NO_PATHCONV=1 docker run -d --name "$server" -p "$port:80" \
    -v "$(host_path "$dist"):/usr/share/nginx/html:ro" \
    -v "$(host_path "$repo/deploy/bundle"):/etc/nginx/conf.d:ro" \
    -v "$(host_path "$incoming"):/srv/upload" \
    nginx:1.28-alpine >/dev/null
  echo "serving $dist on port $port. On each lab machine:"
  echo "  curl -fsSO http://<this laptop's LAN IP>:$port/fetch.sh"
  echo "  bash fetch.sh http://<this laptop's LAN IP>:$port <none|infra|worker|loadgen>[,data]"
  echo "receiving results into $incoming: RESULTS_URL=http://<this laptop's LAN IP>:$port/upload in the cluster file"
}

main() {
  [[ $# -ge 1 ]] || usage
  case "$1" in
    build) [[ $# -eq 2 ]] || usage; build "$2" ;;
    hosts) [[ $# -eq 2 ]] || usage; copy_hosts "$2" ;;
    serve) [[ $# -eq 2 ]] || usage; serve "$2" ;;
    stop)  docker rm -f "$server" >/dev/null && echo "stopped" ;;
    *)     usage ;;
  esac
}

main "$@"
