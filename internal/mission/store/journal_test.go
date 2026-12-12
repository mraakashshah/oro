package store_test

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/store"
)

const id = "0123456789abcdef0123456789abcdef"

func journal(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "missions", "v1")
	if err := store.Create(t.Context(), root, id, []byte(`{"state":"pending"}`)); err != nil {
		t.Fatal(err)
	}
	return root
}

func TestMissionJournal(t *testing.T) {
	root := journal(t)
	ctx := t.Context()
	if err := store.Create(ctx, root, id, []byte("{}")); err == nil {
		t.Fatal("replaced existing mission")
	}
	seq, payload, err := store.Load(ctx, root, id)
	if err != nil || seq != 1 || string(payload) != `{"state":"pending"}` {
		t.Fatal(seq, string(payload), err)
	}
	if err := store.Commit(ctx, root, id, 1, []byte("{")); err == nil {
		t.Fatal("accepted partial JSON")
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	if err := store.Commit(cancelled, root, id, 1, []byte("{}")); err == nil {
		t.Fatal("accepted cancelled commit")
	}
	results := make(chan string, 2)
	for _, proposed := range []string{`{"state":"running"}`, `{"state":"paused"}`} {
		go func() {
			if store.Commit(ctx, root, id, 1, []byte(proposed)) == nil {
				results <- proposed
				return
			}
			results <- ""
		}()
	}
	a, b := <-results, <-results
	if (a == "") == (b == "") {
		t.Fatal("expected exactly one successful writer", a, b)
	}
	if err := store.Commit(ctx, root, id, 1, []byte("{}")); err == nil {
		t.Fatal("stale commit admitted")
	}
	seq, payload, err = store.Load(ctx, root, id)
	if seq != 2 || string(payload) != a+b || err != nil {
		t.Fatal(seq, string(payload), err)
	}
}

func TestJournalCorruption(t *testing.T) {
	for _, sqlText := range []string{
		"UPDATE events SET payload=x'7b7d' WHERE seq=1",
		"DELETE FROM events WHERE seq=2",
		"DELETE FROM events WHERE seq=1",
		"PRAGMA user_version=2",
		"ALTER TABLE events ADD COLUMN extra TEXT",
		"CREATE TRIGGER fake AFTER INSERT ON events BEGIN DELETE FROM events; END",
	} {
		t.Run(sqlText, func(t *testing.T) {
			root := journal(t)
			ctx := t.Context()
			if err := store.Commit(ctx, root, id, 1, []byte(`{"x":2}`)); err != nil {
				t.Fatal(err)
			}
			db, err := sql.Open("sqlite", filepath.Join(root, id, "journal.db"))
			if err != nil {
				t.Fatal(err)
			}
			if _, err = db.ExecContext(ctx, sqlText); err != nil {
				t.Fatal(err)
			}
			if err = db.Close(); err != nil {
				t.Fatal(err)
			}
			if _, _, err = store.Load(ctx, root, id); err == nil {
				t.Fatal("trusted corrupt history")
			}
			if err = store.Commit(ctx, root, id, 2, []byte("{}")); err == nil {
				t.Fatal("appended to corrupt history")
			}
		})
	}
}

func TestJournalPaths(t *testing.T) {
	ctx := t.Context()
	root := journal(t)
	file := filepath.Join(root, id, "journal.db")
	stat, err := os.Stat(file)
	if err != nil || stat.Mode().Perm() != 0o600 {
		t.Fatal(stat, err)
	}
	for _, bad := range []string{"", "../" + id, strings.ToUpper(id)} {
		if err := store.Create(ctx, root, bad, []byte("{}")); err == nil {
			t.Fatal("unsafe ID", bad)
		}
	}
	if err := store.Create(ctx, ".", id, []byte("{}")); err == nil {
		t.Fatal("accepted relative path")
	}
	other := strings.Repeat("f", 32)
	if _, _, err := store.Load(ctx, root, other); err == nil {
		t.Fatal("missing mission read")
	}
	if err := os.Symlink(filepath.Join(root, id), filepath.Join(root, other)); err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, root, other, []byte("{}")); err == nil {
		t.Fatal("followed symlink")
	}
	if err := os.Chmod(file, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err = store.Load(ctx, root, id); err == nil {
		t.Fatal("unsafe permissions")
	}
}

func TestAtomicCreation(t *testing.T) {
	root := filepath.Join(t.TempDir(), "root #1?", "v1")
	ctx := t.Context()
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- store.Create(ctx, root, id, []byte("{}")) }()
	}
	if a, b := <-results, <-results; (a == nil) == (b == nil) {
		t.Fatal(a, b)
	}
	if seq, _, err := store.Load(ctx, root, id); err != nil || seq != 1 {
		t.Fatal(err, seq)
	}
	other := strings.Repeat("d", 32)
	if err := os.Mkdir(filepath.Join(root, other), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := store.Create(ctx, root, other, []byte("{}")); err == nil {
		t.Fatal("adopted orphan mission directory")
	}
}
