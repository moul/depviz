#!/usr/bin/env bash
# Runs a static Linux depviz: checks file(1), the stamped version and the C
# SQLite driver, then creates a database, imports the repository fixture and
# reads it back. Usage: run_test.sh <bin> <arch-pattern> <fixture> <version-file> [runner]
# Needs file (and qemu-aarch64 for arm64) on PATH: pass --test_env=PATH.
set -euo pipefail
bin="$1"
arch="$2"
fixture="$3"
want_version="$(cat "$4")"
runner="${5:-}"
run() { if [ -n "$runner" ]; then "$runner" "$bin" "$@"; else "$bin" "$@"; fi; }
fail() { echo "FAIL: $*" >&2; exit 1; }

desc="$(file -L "$bin")"
echo "file: $desc"
echo "size: $(wc -c <"$bin") bytes"
case "$desc" in
*"$arch"*"statically linked"*) ;;
*) fail "not a static $arch ELF" ;;
esac
if grep -q "requires cgo to work" "$bin"; then fail "go-sqlite3 cgo stub linked"; fi

ver="$(run version)"
echo "version: $ver"
case "$ver" in
"depviz $want_version sqlite=sqlite3/3."*) ;;
*) fail "want 'depviz $want_version sqlite=sqlite3/3.*'" ;;
esac

tmp="${TEST_TMPDIR:-$(mktemp -d)}"
export DEPVIZ_DB="$tmp/state.db"
run init
run ingest events "$fixture"
test -s "$DEPVIZ_DB" || fail "no sqlite db"
echo "sqlite db: $(wc -c <"$DEPVIZ_DB") bytes"
brief="$(run brief)"
echo "$brief" | head -3
case "$brief" in
*"JSONL fixture ingestion"*) ;;
*) fail "brief does not show the fixture" ;;
esac
run gen json --out "$tmp/depviz.json"
grep -q "Bootstrap SQLite work graph" "$tmp/depviz.json" || fail "export misses a fixture node"
echo "OK"
