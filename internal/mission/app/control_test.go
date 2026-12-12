package app_test

import (
	"context"
	"sync/atomic"
	"testing"

	"oro/internal/mission/runner"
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
