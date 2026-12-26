//go:build !cgo_sqlite

package core

import (
	"strings"

	_ "modernc.org/sqlite"
)

// sqliteDriver is the database/sql driver name. The default build uses
// modernc.org/sqlite (pure Go, CGO_ENABLED=0). Build with -tags cgo_sqlite
// to use github.com/mattn/go-sqlite3 instead.
const sqliteDriver = "sqlite"

// storeDSN appends the connection pragmas the driver applies to every pooled
// connection. busy_timeout is per-connection (so it must live here, not in a
// one-off Exec), journal_mode=WAL is persisted on the database file, and
// foreign_keys is per-connection too.
func storeDSN(path string) string {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	return path + sep + "_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)"
}
