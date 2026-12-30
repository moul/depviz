package core

import (
	"context"
	"strings"
	"testing"
)

func queryPlan(t *testing.T, s *Store, query string, args ...any) string {
	t.Helper()
	rows, err := s.db.Query(`EXPLAIN QUERY PLAN `+query, args...)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id, parent, notused int
		var detail string
		if err := rows.Scan(&id, &parent, &notused, &detail); err != nil {
			t.Fatal(err)
		}
		out = append(out, detail)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	return strings.Join(out, " | ")
}

func TestShippedQueriesUseIndexes(t *testing.T) {
	ctx := context.Background()
	s, err := OpenStore(ctx, t.TempDir()+"/state.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct {
		name  string
		query string
		args  []any
		want  string
		never string
	}{
		{"snapshot", snapshotNodesSQL, []any{DefaultBoardID}, "SEARCH sr USING INDEX source_refs_node", "SCAN sr"},
		{"board metrics and list", boardMetricsNodesSQL, []any{LocalSourceID, DefaultBoardID}, "SEARCH sr USING INDEX source_refs_node", "SCAN sr"},
		{"delete source refs by node", deleteSourceRefsByNodeSQL, []any{"note:x"}, "source_refs_node (node_id=?)", "SCAN source_refs"},
		{"node delete cascade", `DELETE FROM nodes WHERE id = ?`, []any{"note:x"}, "source_refs_node (node_id=?)", "SCAN source_refs"},
		{"board sync state", boardSyncStateSQL, []any{DefaultBoardID}, "events_type_object (type=? AND object_id=?)", "SCAN events"},
		{"board status counts", boardStatusCountsSQL, []any{"t", DefaultBoardID}, "events_type_object (type=? AND object_id=?)", "SCAN events"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plan := queryPlan(t, s, tc.query, tc.args...)
			if !strings.Contains(plan, tc.want) || strings.Contains(plan, tc.never) {
				t.Fatalf("plan = %q, want %q and no %q", plan, tc.want, tc.never)
			}
		})
	}
}

// A database created before the indexes existed gets them at the next open,
// and keeps its rows.
func TestOpenStoreAddsIndexesToExistingDatabase(t *testing.T) {
	ctx := context.Background()
	path := t.TempDir() + "/state.db"
	s, err := OpenStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CreateNote(ctx, DefaultBoardID, "kept across the upgrade"); err != nil {
		t.Fatal(err)
	}
	for _, stmt := range []string{`DROP INDEX source_refs_node`, `DROP INDEX events_type_object`} {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}

	s, err = OpenStore(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	for _, tc := range []struct{ index, table string }{
		{"source_refs_node", "source_refs"},
		{"events_type_object", "events"},
	} {
		var table string
		if err := s.db.QueryRowContext(ctx, `SELECT tbl_name FROM sqlite_master WHERE type = 'index' AND name = ?`, tc.index).Scan(&table); err != nil {
			t.Fatalf("index %s: %v", tc.index, err)
		}
		if table != tc.table {
			t.Fatalf("index %s on %q, want %q", tc.index, table, tc.table)
		}
	}
	snap, err := s.Snapshot(ctx, DefaultBoardID)
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Nodes) != 1 || snap.Nodes[0].SourceID != LocalSourceID {
		t.Fatalf("nodes after reopen = %+v", snap.Nodes)
	}
}
