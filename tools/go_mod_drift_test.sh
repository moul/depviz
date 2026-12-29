#!/usr/bin/env bash
# Fails when Bazel compiles a Go module at a version other than go.mod's.
# go_deps merges the go.mod of every Bazel module (rules_go, gazelle) with
# ours and takes the highest version; go_deps.config(checks = "error") only
# looks at direct requires, so an "// indirect" one can move silently.
# MODULE.bazel.lock lists every go.mod require go_deps saw; the highest
# version per module is the one Bazel builds (the lock is kept current by
# --lockfile_mode=error).
# Usage: go_mod_drift_test.sh <go.mod> <MODULE.bazel.lock> <allow file>
# Allow file lines: "<module> <go.mod version> <Bazel version>  # why".
set -euo pipefail
gomod="$1"
lock="$2"
allow="$3"

requires() {
	awk '/^require \($/ {b=1; next} b && /^\)/ {b=0} b && NF>=2 {print $1, $2}
		/^require [^(]/ {print $2, $3}' "$gomod"
}
locked() {
	awk -F'"' '/"importpath":/ {p=$4} /"version":/ && p!="" {print p, $4; p=""}' "$lock"
}

all="$(locked)"
fail=0
while read -r mod want; do
	got="$(printf '%s\n' "$all" | awk -v m="$mod" '$1==m {print $2}' | sort -V | tail -1)"
	[ -n "$got" ] || { echo "FAIL: $mod missing from MODULE.bazel.lock: run bazel mod tidy"; fail=1; continue; }
	[ "$got" = "$want" ] && continue
	if awk -v m="$mod" -v w="$want" -v g="$got" '$1==m && $2==w && $3==g {f=1} END {exit !f}' "$allow"; then
		echo "allowed: $mod go.mod $want, Bazel $got"
	else
		echo "FAIL: $mod go.mod $want, Bazel builds $got: bump it in go.mod, or allow it in $(basename "$allow")"
		fail=1
	fi
done <<EOF
$(requires)
EOF

# A stale exception fails too, so the allow file cannot rot.
while read -r mod want got _; do
	case "$mod" in "" | "#"*) continue ;; esac
	cur="$(printf '%s\n' "$all" | awk -v m="$mod" '$1==m {print $2}' | sort -V | tail -1)"
	if ! requires | grep -q "^$mod $want$" || [ "$cur" != "$got" ]; then
		echo "FAIL: stale exception: $mod $want $got (go.mod/Bazel now differ or agree)"
		fail=1
	fi
done <"$allow"

[ "$fail" = 0 ] && echo "OK: Bazel Go modules match go.mod, exceptions listed above"
exit "$fail"
