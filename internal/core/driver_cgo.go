//go:build cgo_sqlite

package core

import (
	"strings"

	_ "github.com/mattn/go-sqlite3"
)

// sqliteDriver is the database/sql driver name registered by
// github.com/mattn/go-sqlite3 (SQLite in C, needs cgo).
const sqliteDriver = "sqlite3"

// storeDSN applies the same per-connection pragmas as the default build.
// mattn ignores unknown DSN keys, so the modernc "_pragma=name(value)" form
// would silently drop all three: it needs its own keys. mattn also compiles
// SQLite with SQLITE_DEFAULT_WAL_SYNCHRONOUS=1 (NORMAL, no fsync per commit);
// synchronous=FULL keeps the durability of the default build.
func storeDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_busy_timeout=5000&_journal_mode=WAL&_foreign_keys=1&_synchronous=FULL"
}
