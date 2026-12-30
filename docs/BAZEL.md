# Bazel build (optional)

`go build`, `go test` and `make` are unchanged and stay the daily tools. They
use the default pure Go SQLite (modernc.org/sqlite). Bazel builds release
binaries with SQLite in C (`-tags cgo_sqlite`, mattn/go-sqlite3) for 7
targets from one machine, with clang, lld and the sysroots of hermetic-llvm.
No system C compiler is used.

## Commands

```sh
bazel test //...                          # Go tests, both SQLite drivers, gazelle and go.mod checks
bazel build //cmd/depviz                  # host binary, SQLite in C, stamped version
bazel test --test_env=PATH //e2e          # 7 targets; runs the 2 static ones (needs file, qemu-aarch64)
bazel run //:gazelle                      # after adding a Go file or an import
bazel mod tidy                            # after adding a module to go.mod
```

The e2e tests check the stamped version, so `.bazelrc` has:

```
common --lockfile_mode=error
common --stamp
common "--workspace_status_command=bash tools/workspace_status.sh"
```

The Go version comes from the `toolchain` line of go.mod. The Go modules come
from go.mod and go.sum. `//tools:go_mod_drift_test` fails when Bazel builds a
module at another version than go.mod; exceptions live in
`tools/go_mod_drift.allow` with a reason.

## Version

`depviz version` prints `depviz <version> sqlite=<driver>/<SQLite version>`.
Bazel stamps `git describe --tags --always --dirty --abbrev=12` through
`tools/workspace_status.sh`; `go install ...@vX` gets the module version;
a plain `go build` in a checkout prints the pseudo version go records.

## Second checkout or worktree

Each checkout has its own Bazel output base, so a new worktree rebuilds
clang's runtimes, the Go SDK and SQLite for every target. Share the work
across checkouts with a disk cache and a repository cache in `user.bazelrc`
(gitignored, imported by `.bazelrc`):

```
common --disk_cache=~/.cache/bazel-disk
common --repository_cache=~/.cache/bazel-repo
```

The disk cache grows without bound; prune it with
`find ~/.cache/bazel-disk -type f -atime +30 -delete`, or set
`--experimental_disk_cache_gc_max_size=20G` (Bazel 7.4 and later).
