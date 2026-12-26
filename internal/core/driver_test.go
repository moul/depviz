package core

import (
	"context"
	"path/filepath"
	"testing"
)

// TestDriverParity pins the semantics both SQLite drivers must share: foreign
// keys enforced, times stored as RFC3339 text, NULL archived_at, VACUUM INTO.
func TestDriverParity(t *testing.T) {
	ctx := context.Background()
	s, err := OpenStore(ctx, filepath.Join(t.TempDir(), "state.db"))
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()

	// mattn compiles with SQLITE_DEFAULT_WAL_SYNCHRONOUS=1, modernc with 2.
	var sync int
	if err := s.db.QueryRowContext(ctx, "PRAGMA synchronous").Scan(&sync); err != nil {
		t.Fatal(err)
	}
	if sync != 2 {
		t.Fatalf("synchronous = %d, want 2 (FULL)", sync)
	}

	if err := s.UpsertSourceRef(ctx, "missing-node", LocalSourceID, "x", ""); err == nil {
		t.Fatal("source_ref with missing node accepted: foreign_keys not enforced")
	}

	if err := s.UpsertNode(ctx, Node{ID: "n1", Title: "one", UpdatedAt: parseTime("2026-01-02T03:04:05Z")}); err != nil {
		t.Fatal(err)
	}
	var typ, updated string
	var archived *string
	if err := s.db.QueryRowContext(ctx, `SELECT typeof(updated_at), updated_at, archived_at FROM nodes WHERE id = ?`, "n1").
		Scan(&typ, &updated, &archived); err != nil {
		t.Fatal(err)
	}
	if typ != "text" || updated != "2026-01-02T03:04:05Z" || archived != nil {
		t.Fatalf("got typeof=%q updated=%q archived=%v", typ, updated, archived)
	}
	if got := parseTime(updated); got.IsZero() {
		t.Fatalf("parseTime(%q) is zero", updated)
	}

	if err := s.Backup(ctx, filepath.Join(t.TempDir(), "backup.db")); err != nil {
		t.Fatal(err)
	}
}
