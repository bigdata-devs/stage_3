#!/usr/bin/env bash
# Run on each lab machine to get its part of a lab bundle (DECISIONS.md #21), served by
# scripts/bundle.sh from the load-generator laptop or copied to a USB stick:
#   curl -fsSO http://<laptop>:8090/fetch.sh
#   bash fetch.sh <http://<laptop>:8090 | /path/to/bundle-folder> <none|infra|worker|loadgen>[,data] [destination]
# It checks every file against the bundle's manifest (SHA-256), unpacks the repository into the
# destination (default ~/boogle), copies the lab cluster files the bundle lists in hosts.txt
# (lab.hosts, lab-b.hosts), and loads the Docker images the machine kind needs (none: code only,
# for the inventory before Docker is checked). Add ,data on the machines with a MongoDB member
# (DECISIONS.md #26; in Design B also the rs1 machines, DECISIONS.md #3): infra,data or worker,data.
# loadgen, the sixth computer (DECISIONS.md #22), also gets the book mirror: mirror.tar.gz is
# unpacked into corpus/mirror, which its mirror container serves.
# Running it again only fetches and loads what changed, such as a corrected cluster file.
set -euo pipefail

source_location="${1:-}"
kind="${2:-}"
destination="${3:-$HOME/boogle}"
cache="$destination/.bundle"

die() { echo "fetch.sh: $*" >&2; exit 1; }

[[ -n "$source_location" ]] || die "usage: bash fetch.sh <bundle URL or folder> <none|infra|worker|loadgen>[,data] [destination]"
[[ "$kind" =~ ^(none|infra|worker|loadgen|infra,data|worker,data)$ ]] ||
  die "kind must be none, infra, worker, loadgen, infra,data or worker,data, not '$kind'"

get() {
  local name="$1" target="$2"
  if [[ "$source_location" == http://* || "$source_location" == https://* ]]; then
    if command -v curl >/dev/null 2>&1; then
      curl -fsS -o "$target" "$source_location/$name"
    else
      wget -q -O "$target" "$source_location/$name"
    fi
  else
    cp "$source_location/$name" "$target"
  fi
}

verified() {
  local file="$1" expected="$2"
  [[ -f "$file" && "$(sha256sum "$file" | cut -d' ' -f1)" == "$expected" ]]
}

fetch_verified() {
  local name="$1" expected="$2" target="$cache/$1"
  mkdir -p "$(dirname "$target")"
  verified "$target" "$expected" && return 0
  echo "downloading $name"
  get "$name" "$target"
  verified "$target" "$expected" || die "$name does not match its SHA-256 in the manifest"
}

needs() {
  local wanted
  for wanted in ${kind//,/ }; do
    [[ ",$1," == *",$wanted,"* ]] && return 0
  done
  return 1
}

unpack_source() {
  local kinds file sum
  read -r _ kinds file sum < <(grep '^source ' "$cache/manifest.txt")
  fetch_verified "$file" "$sum"
  mkdir -p "$destination"
  tar -xzf "$cache/$file" -C "$destination" --strip-components=1
  update_cluster_files
}

cluster_file_names() {
  if get hosts.txt "$cache/hosts.txt" 2>/dev/null; then
    cat "$cache/hosts.txt"
  else
    echo lab.hosts
  fi
}

update_cluster_files() {
  local name target
  for name in $(cluster_file_names); do
    [[ "$name" =~ ^lab[A-Za-z0-9_-]*\.hosts$ ]] || die "unexpected cluster file name in hosts.txt: $name"
    target="$destination/deploy/cluster/$name"
    if get "$name" "$target.new" 2>/dev/null; then
      mv "$target.new" "$target"
      echo "$name updated"
    else
      rm -f "$target.new"
    fi
  done
}

docker_usable() {
  command -v docker >/dev/null 2>&1 && docker info >/dev/null 2>&1
}

load_images() {
  local kinds file image sum marker
  while read -r _ kinds file image sum; do
    needs "$kinds" || continue
    marker="$cache/loaded/$sum"
    [[ -f "$marker" ]] && docker image inspect "$image" >/dev/null 2>&1 && continue
    fetch_verified "$file" "$sum"
    echo "loading $image"
    docker load -i "$cache/$file" >/dev/null
    mkdir -p "$cache/loaded"
    touch "$marker"
  done < <(grep '^image ' "$cache/manifest.txt")
}

unpack_mirror() {
  local kinds file sum marker
  read -r _ kinds file sum < <(grep '^mirror ' "$cache/manifest.txt") || die "the bundle has no book mirror (mirror.tar.gz)"
  marker="$cache/unpacked/$sum"
  [[ -f "$marker" && -d "$destination/corpus/mirror" ]] && return 0
  fetch_verified "$file" "$sum"
  echo "unpacking the book mirror into $destination/corpus/mirror"
  rm -rf "$destination/corpus/mirror"
  mkdir -p "$destination/corpus"
  tar -xzf "$cache/$file" -C "$destination/corpus"
  mkdir -p "$cache/unpacked"
  touch "$marker"
}

main() {
  mkdir -p "$cache"
  get manifest.txt "$cache/manifest.txt" || die "cannot read manifest.txt from $source_location"
  unpack_source
  echo "code of $(grep '^ref ' "$cache/manifest.txt" | cut -d' ' -f2) ($(grep '^commit ' "$cache/manifest.txt" | cut -d' ' -f2)) in $destination"
  [[ "$kind" == none ]] && return 0
  if needs loadgen; then unpack_mirror; fi
  if ! docker_usable; then
    echo "fetch.sh: docker is missing or needs sudo here; the code is unpacked, the images are not loaded" >&2
    echo "fetch.sh: run $destination/scripts/lab_inventory.sh and note it in the inventory" >&2
    exit 3
  fi
  load_images
  echo "images for a $kind machine loaded. Next: cd $destination && scripts/node.sh up <this machine's name>"
}

main
