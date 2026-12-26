//go:build cgo_sqlite

package core

import (
	"database/sql"
	"path/filepath"
	"testing"
)

// TestCgoDSNIgnoresModerncPragmas documents why storeDSN differs per driver:
// mattn silently ignores the modernc "_pragma=name(value)" keys.
func TestCgoDSNIgnoresModerncPragmas(t *testing.T) {
	db, err := sql.Open(sqliteDriver, filepath.Join(t.TempDir(), "x.db")+"?_pragma=foreign_keys(ON)&_pragma=journal_mode(WAL)")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var fk int
	var journal string
	if err := db.QueryRow("PRAGMA foreign_keys").Scan(&fk); err != nil {
		t.Fatal(err)
	}
	if err := db.QueryRow("PRAGMA journal_mode").Scan(&journal); err != nil {
		t.Fatal(err)
	}
	if fk != 0 || journal == "wal" {
		t.Fatalf("mattn now honours _pragma (fk=%d journal=%s): storeDSN can be shared", fk, journal)
	}
}
