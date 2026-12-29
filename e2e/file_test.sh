#!/usr/bin/env bash
# Build-only cross check: file(1) matches a pattern and the go-sqlite3 cgo
# stub text is absent. Usage: file_test.sh <bin> <pattern>.
# Needs file on PATH: pass --test_env=PATH.
set -euo pipefail
desc="$(file -L "$1")"
echo "file: $desc"
echo "size: $(wc -c <"$1") bytes"
case "$desc" in
*"$2"*) ;;
*) echo "FAIL: expected $2" >&2; exit 1 ;;
esac
if grep -q "requires cgo to work" "$1"; then
	echo "FAIL: go-sqlite3 cgo stub linked, SQLite is not real" >&2
	exit 1
fi
echo "no cgo stub"
