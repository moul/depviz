package core

import (
	"context"
	"fmt"
	"maps"
	"testing"
)

const importTestRepo = "o/r"

// importTestCards returns 5 issues and 5 pull requests; issue bodies link to
// earlier issues and to #99, which is outside the set and becomes a placeholder.
func importTestCards() ([]ghIssue, []ghPR) {
	var issues []ghIssue
	var prs []ghPR
	for n := 1; n <= 5; n++ {
		body := "Blocked by #99"
		if n > 1 {
			body = fmt.Sprintf("Depends on #%d, #99", n-1)
		}
		issues = append(issues, ghIssue{Number: n, Title: fmt.Sprintf("issue %d", n), State: "OPEN", Body: body,
			URL: fmt.Sprintf("https://github.com/%s/issues/%d", importTestRepo, n), UpdatedAt: "2026-01-02T03:04:05Z"})
	}
	for n := 6; n <= 10; n++ {
		prs = append(prs, ghPR{Number: n, Title: fmt.Sprintf("pr %d", n), State: "OPEN", Body: fmt.Sprintf("Closes #%d", n-5),
			URL: fmt.Sprintf("https://github.com/%s/pull/%d", importTestRepo, n), UpdatedAt: "2026-01-02T03:04:05Z"})
	}
	return issues, prs
}

func tableCounts(t *testing.T, s *Store, tables ...string) map[string]int {
	t.Helper()
	out := map[string]int{}
	for _, table := range tables {
		var n int
		if err := s.db.QueryRow(`SELECT COUNT(*) FROM ` + table).Scan(&n); err != nil {
			t.Fatal(err)
		}
		out[table] = n
	}
	return out
}

// countsAfterImport imports the first k cards (issues first, as the import
// orders them) into a fresh store and returns the table counts.
func countsAfterImport(t *testing.T, k int, tables ...string) map[string]int {
	t.Helper()
	ctx := context.Background()
	s, err := OpenStore(ctx, t.TempDir()+"/ref.db")
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	issues, prs := importTestCards()
	if k <= len(issues) {
		issues, prs = issues[:k], nil
	} else {
		prs = prs[:k-len(issues)]
	}
	if _, err := importGitHubItems(ctx, s, importTestRepo, issues, prs); err != nil {
		t.Fatal(err)
	}
	return tableCounts(t, s, tables...)
}

func TestGitHubImportInterrupted(t *testing.T) {
	tables := []string{"sources", "nodes", "source_refs", "board_items", "edges", "events"}
	for _, tc := range []struct {
		name          string
		batch         int
		wantCommitted int // cards before the failing batch
	}{
		{"one batch leaves the database as before", 100, 0},
		{"batches keep earlier batches and resume", 3, 6},
	} {
		t.Run(tc.name, func(t *testing.T) {
			defer func(old int) { githubImportBatch = old }(githubImportBatch)
			githubImportBatch = tc.batch
			ctx := context.Background()
			s, err := OpenStore(ctx, t.TempDir()+"/state.db")
			if err != nil {
				t.Fatal(err)
			}
			defer s.Close()
			// Card 8 of 10 fails inside SQLite, in the middle of its batch.
			if _, err := s.db.ExecContext(ctx, `CREATE TRIGGER fail_card BEFORE INSERT ON nodes
				WHEN NEW.id = 'gh:o/r!8' BEGIN SELECT RAISE(ABORT, 'injected failure'); END`); err != nil {
				t.Fatal(err)
			}
			issues, prs := importTestCards()
			n, err := importGitHubItems(ctx, s, importTestRepo, issues, prs)
			if err == nil {
				t.Fatal("import succeeded, want the injected failure")
			}
			if n != tc.wantCommitted {
				t.Fatalf("committed = %d, want %d (err: %v)", n, tc.wantCommitted, err)
			}
			// Exactly the committed cards are there, with all their rows.
			if got, want := tableCounts(t, s, tables...), countsAfterImport(t, tc.wantCommitted, tables...); !maps.Equal(got, want) {
				t.Fatalf("after failure = %v, want %v", got, want)
			}
			if ok, err := s.nodeExists(ctx, "gh:o/r!7"); err != nil || ok {
				t.Fatalf("card 7 of the failed batch present = %v (err %v), want rolled back", ok, err)
			}

			// Running the sync again finishes the import.
			if _, err := s.db.ExecContext(ctx, `DROP TRIGGER fail_card`); err != nil {
				t.Fatal(err)
			}
			if n, err := importGitHubItems(ctx, s, importTestRepo, issues, prs); err != nil || n != 10 {
				t.Fatalf("rerun = %d, %v, want 10, nil", n, err)
			}
			graph := tables[:len(tables)-1] // reruns append events by design
			if got, want := tableCounts(t, s, graph...), countsAfterImport(t, 10, graph...); !maps.Equal(got, want) {
				t.Fatalf("after rerun = %v, want %v", got, want)
			}
		})
	}
}
