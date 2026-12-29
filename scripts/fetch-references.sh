#!/usr/bin/env bash
#
# Fetches the hub's Unicode data files and its conformance suite into the gitignored .references/
# directory: the ucd/ and conformance/ directories of ltr8-unicode-identifier, the repository the
# ports of this library share, and beside them a file PIN, the commit fetched. internal/gen
# generates the tables of this package from the data files, byte for byte as unicode.org serves
# them. conformance/ holds the suite's cases and the tools that plant faults in them: hubsuite/ asks
# this library every case but those of a capability it declares lacking, and holds PIN to the commit
# its adapter states.
#
# It is pinned to a commit by its full SHA, never a branch or a tag: the data a table is generated
# from and the cases this library is held to change with a deliberate commit here and with nothing
# else.
#
# It also fetches NormalizationTest.txt of the two versions of Unicode that a Go of this library's
# range has, 15.0.0 and 17.0.0, which the hub does not hold, from unicode.org, each held to its
# SHA-256. normalization_test.go holds this library's forms to Unicode's own over them.
#
# Idempotent: re-running fetches only what changed. Pass --force to fetch from scratch.

set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
REF_DIR="$REPO_ROOT/.references"

HUB_REPO="https://github.com/ltr8-io/ltr8-unicode-identifier"
HUB_PIN="ec686f6255a1928665003d5ad969ce2b243de3cf"

if [ "${1:-}" = "--force" ]; then
  echo "==> --force: removing $REF_DIR"
  rm -rf "$REF_DIR"
fi

# fetch_pinned <dir> <url> <commit> <path>...
# Shallow-fetches exactly one commit into a checkout at <dir> that holds the paths given alone:
# what else the repository holds is its own instructions and tools, and a copy of them inside this
# tree would be read as this repository's.
fetch_pinned() {
  local dir="$1" url="$2" ref="$3"
  shift 3
  local path="$REF_DIR/$dir"
  mkdir -p "$(dirname "$path")"

  if [ ! -d "$path/.git" ]; then
    echo "==> cloning $dir"
    rm -rf "$path"
    git init --quiet "$path"
    git -C "$path" remote add origin "$url"
  fi
  git -C "$path" sparse-checkout set --no-cone "$@"

  local head wanted
  head="$(git -C "$path" rev-parse --verify --quiet HEAD || true)"
  wanted="$(git -C "$path" rev-parse --verify --quiet "$ref^{commit}" || true)"
  if [ -n "$head" ] && [ "$head" = "$wanted" ]; then
    echo "==> $dir already at $ref"
    git -C "$path" rev-parse HEAD > "$path/PIN"
    return
  fi

  echo "==> fetching $dir @ $ref"
  git -C "$path" fetch --depth 1 --quiet origin "$ref"
  git -C "$path" checkout --quiet --detach FETCH_HEAD
  git -C "$path" rev-parse HEAD > "$path/PIN"
  echo "    $dir -> $(git -C "$path" rev-parse --short HEAD)"
}

# fetch_file <path> <url> <sha256>
# Downloads to a file, never into a pipe, and keeps it only where its digest is the one stated.
fetch_file() {
  local path="$REF_DIR/$1" url="$2" digest="$3"
  if [ -f "$path" ] && [ "$(shasum -a 256 "$path" | cut -d' ' -f1)" = "$digest" ]; then
    echo "==> $1 already fetched"
    return
  fi
  echo "==> fetching $1"
  mkdir -p "$(dirname "$path")"
  curl --fail --silent --show-error --location --retry 3 --retry-all-errors --max-time 300 \
    --output "$path.part" "$url"
  if [ "$(shasum -a 256 "$path.part" | cut -d' ' -f1)" != "$digest" ]; then
    rm -f "$path.part"
    echo "$1 is not the file whose digest is $digest" >&2
    exit 1
  fi
  mv "$path.part" "$path"
}

fetch_pinned hubs/ltr8-unicode-identifier "$HUB_REPO" "$HUB_PIN" /ucd/ /conformance/

fetch_file unicode/15.0.0/NormalizationTest.txt \
  "https://www.unicode.org/Public/15.0.0/ucd/NormalizationTest.txt" \
  "fb9ac8cc154a80cad6caac9897af55a4e75176af6f4e2bb6edc2bf8b1d57f326"
fetch_file unicode/17.0.0/NormalizationTest.txt \
  "https://www.unicode.org/Public/17.0.0/ucd/NormalizationTest.txt" \
  "5019ffd530751a741900c849c0e010332f142a3612234639bd200b82138a87db"

echo
echo "References ready in .references/"
