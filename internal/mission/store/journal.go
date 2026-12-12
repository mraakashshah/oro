// Package store persists a mission's ordered JSON snapshots in one private SQLite database.
package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite" // Register the SQLite driver for journal connections.
)

const (
	eventsSchema = "CREATE TABLE events(seq INTEGER PRIMARY KEY, payload BLOB NOT NULL, digest BLOB NOT NULL) STRICT"
	headSchema   = "CREATE TABLE head(slot INTEGER PRIMARY KEY CHECK(slot=1), seq INTEGER NOT NULL, digest BLOB NOT NULL) STRICT"
)

type snapshot struct {
	seq     int64
	payload []byte
	digest  []byte
}

func (s snapshot) next(payload []byte) snapshot {
	h := sha256.New()
	h.Write(s.digest)
	h.Write(binary.BigEndian.AppendUint64(nil, uint64(s.seq+1)))
	h.Write(payload)
	return snapshot{s.seq + 1, payload, h.Sum(nil)}
}

func transact(ctx context.Context, path string, write bool, fn func(*sql.Tx) error) error {
	flags := "mode=ro"
	if write {
		flags = "mode=rw&_txlock=immediate"
	}
	uri := url.URL{Scheme: "file", Path: path, RawQuery: flags + "&_pragma=busy_timeout(5000)&_pragma=trusted_schema(OFF)&_pragma=synchronous(FULL)"}
	db, err := sql.Open("sqlite", uri.String())
	if err != nil {
		return fmt.Errorf("open mission journal: %w", err)
	}
	defer db.Close()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin journal transaction: %w", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit journal: %w", err)
	}
	return nil
}

func verifySchema(ctx context.Context, tx *sql.Tx) error {
	var version, total, known int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return fmt.Errorf("journal version: %w", err)
	}
	if version != 1 {
		return fmt.Errorf("unsupported journal version %d", version)
	}
	if err := tx.QueryRowContext(ctx, "SELECT count(*), count(*) FILTER (WHERE sql IN (?,?)) FROM sqlite_schema", eventsSchema, headSchema).Scan(&total, &known); err != nil {
		return fmt.Errorf("journal schema: %w", err)
	}
	if total != 2 || known != 2 {
		return errors.New("unexpected mission journal schema")
	}
	return nil
}

func replay(ctx context.Context, tx *sql.Tx, id string) (snapshot, error) {
	if err := verifySchema(ctx, tx); err != nil {
		return snapshot{}, err
	}
	var head snapshot
	if err := tx.QueryRowContext(ctx, "SELECT seq,digest FROM head WHERE slot=1").Scan(&head.seq, &head.digest); err != nil {
		return snapshot{}, fmt.Errorf("journal head: %w", err)
	}
	rows, err := tx.QueryContext(ctx, "SELECT seq,payload,digest FROM events ORDER BY seq")
	if err != nil {
		return snapshot{}, fmt.Errorf("read events: %w", err)
	}
	defer rows.Close()
	last := snapshot{digest: []byte(id)}
	for rows.Next() {
		var event snapshot
		if err := rows.Scan(&event.seq, &event.payload, &event.digest); err != nil {
			return snapshot{}, fmt.Errorf("scan event: %w", err)
		}
		last = last.next(event.payload)
		if event.seq != last.seq || !bytes.Equal(last.digest, event.digest) || !json.Valid(event.payload) {
			return snapshot{}, fmt.Errorf("corrupt journal event %d", event.seq)
		}
	}
	if err := rows.Err(); err != nil {
		return snapshot{}, fmt.Errorf("replay events: %w", err)
	}
	if last.seq == 0 || last.seq != head.seq || !bytes.Equal(last.digest, head.digest) {
		return snapshot{}, errors.New("journal head mismatch")
	}
	return last, nil
}

// Load verifies the whole chain and returns the latest committed snapshot.
func Load(ctx context.Context, root, id string) (seq int64, payload []byte, err error) {
	path, err := journalPath(root, id, false)
	if err != nil {
		return 0, nil, err
	}
	var last snapshot
	err = transact(ctx, path, false, func(tx *sql.Tx) error {
		var e error
		last, e = replay(ctx, tx, id)
		return e
	})
	if err != nil {
		return 0, nil, err
	}
	return last.seq, last.payload, nil
}

func appendEvent(ctx context.Context, tx *sql.Tx, event snapshot) error {
	if _, err := tx.ExecContext(ctx, "INSERT INTO events VALUES(?,?,?)", event.seq, event.payload, event.digest); err != nil {
		return fmt.Errorf("append mission event: %w", err)
	}
	result, err := tx.ExecContext(ctx, "UPDATE head SET seq=?,digest=? WHERE slot=1 AND seq=?", event.seq, event.digest, event.seq-1)
	if err != nil {
		return fmt.Errorf("update mission head: %w", err)
	}
	if n, err := result.RowsAffected(); err != nil || n != 1 {
		return errors.New("mission head changed")
	}
	return nil
}

// Commit atomically appends a snapshot only if expected still identifies the head.
func Commit(ctx context.Context, root, id string, expected int64, payload []byte) error {
	if !json.Valid(payload) {
		return errors.New("invalid JSON snapshot")
	}
	path, err := journalPath(root, id, false)
	if err != nil {
		return err
	}
	return transact(ctx, path, true, func(tx *sql.Tx) error {
		last, err := replay(ctx, tx, id)
		if err != nil {
			return err
		}
		if last.seq != expected {
			return fmt.Errorf("stale mission sequence %d, current %d", expected, last.seq)
		}
		return appendEvent(ctx, tx, last.next(payload))
	})
}

// Create publishes the initial snapshot without replacing a previous journal.
func Create(ctx context.Context, root, id string, payload []byte) error {
	if !json.Valid(payload) {
		return errors.New("invalid JSON snapshot")
	}
	path, err := journalPath(root, id, true)
	if err != nil {
		return err
	}
	return publish(path, func(temp string) error {
		return transact(ctx, temp, true, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, eventsSchema+";"+headSchema+";PRAGMA user_version=1; INSERT INTO head VALUES(1,0,x'')"); err != nil {
				return fmt.Errorf("initialize mission journal: %w", err)
			}
			return appendEvent(ctx, tx, snapshot{digest: []byte(id)}.next(payload))
		})
	})
}
