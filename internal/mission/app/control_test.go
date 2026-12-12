package app_test

import (
	"context"
	"path/filepath"
	"sync/atomic"
	"testing"

	"oro/internal/mission/runner"
	"oro/internal/mission/store"
)

type counted struct {
	*observer
	calls atomic.Int32
}

func (d *counted) Run(ctx context.Context, a runner.Artifact, args []string, in []byte) (runner.Result, error) {
	d.calls.Add(1)
	return d.observer.Run(ctx, a, args, in)
}

func TestControlFencesLateWorker(t *testing.T) {
	for _, action := range []string{"pause", "cancel"} {
		t.Run(action, func(t *testing.T) {
			d := &observer{began: make(chan struct{}), release: make(chan struct{})}
			l, id := interrupted(t, d, "reproducing")
			c := &counted{observer: d}
			l.Executor = c
			done := make(chan error, 1)
			go func() { _, err := l.Apply(t.Context(), id, "resume", 0, ""); done <- err }()
			<-d.began
			s, err := l.Apply(t.Context(), id, action, 0, "")
			close(d.release)
			late := <-done
			if err != nil || late == nil || c.calls.Load() != 0 {
				t.Fatalf("control %v, late %v, probes %d", err, late, c.calls.Load())
			}
			again, err := l.Apply(t.Context(), id, action, 0, "")
			if err != nil || again.Seq != s.Seq {
				t.Fatal("control retry appended twice")
			}
			next, err := l.Apply(t.Context(), id, "resume", 0, "")
			if action == "cancel" {
				if s.State != "cancelled" || err == nil {
					t.Fatal("cancel bypass")
				}
			} else if s.State != "paused" || err != nil || next.State != "awaiting_decision" || c.calls.Load() != 1 {
				t.Fatalf("%+v %v", next, err)
			}
		})
	}
}
func TestPauseUnknownModel(t *testing.T) {
	l, id := interrupted(t, &observer{}, "implementing")
	if _, err := l.Apply(t.Context(), id, "pause", 0, ""); err != nil {
		t.Fatal(err)
	}
	s, err := l.Apply(t.Context(), id, "resume", 0, "")
	if err != nil || s.State != "needs_attention" {
		t.Fatal(s, err)
	}
}

func TestStopDuringPublication(t *testing.T) {
	l, id := interrupted(t, &observer{}, "reviewed_local")
	ctx := t.Context()
	root := filepath.Join(l.Root, id, "delivery")
	if err := store.Create(ctx, root, id, []byte(`{"phase":"creating"}`)); err != nil {
		t.Fatal(err)
	}
	s, err := l.Apply(ctx, id, "cancel", 0, "")
	if err != nil || s.State != "stopping" {
		t.Fatalf("%s %v", s.State, err)
	}
	if _, err = l.Apply(ctx, id, "pause", 0, ""); err == nil {
		t.Fatal("paused stopping")
	}
	if err = store.Commit(ctx, root, id, 1, []byte(`{"phase":"stopped","url":"https://github.com/test/example/pull/5"}`)); err != nil {
		t.Fatal(err)
	}
	s, err = l.Apply(ctx, id, "cancel", 0, "")
	if err != nil || s.State != "cancelled" {
		t.Fatalf("%s %v", s.State, err)
	}
}

func TestProofCannotPause(t *testing.T) {
	l, id := interrupted(t, &observer{}, "proof_pending")
	if _, err := l.Apply(t.Context(), id, "pause", 0, ""); err == nil {
		t.Fatal("paused pending proof")
	}
}
