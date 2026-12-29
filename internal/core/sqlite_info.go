package core

import (
	"context"
	"database/sql"
)

// SQLiteInfo returns the database/sql driver name of this build ("sqlite" for
// the pure Go default, "sqlite3" with -tags cgo_sqlite) and the version of the
// SQLite library it links, from an in-memory database.
func SQLiteInfo(ctx context.Context) (driver, version string, err error) {
	db, err := sql.Open(sqliteDriver, ":memory:")
	if err != nil {
		return sqliteDriver, "", err
	}
	defer db.Close()
	err = db.QueryRowContext(ctx, "SELECT sqlite_version()").Scan(&version)
	return sqliteDriver, version, err
}
