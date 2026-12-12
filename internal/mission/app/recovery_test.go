package app_test

import (
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
	"oro/internal/mission/runner"
	"oro/internal/mission/store"
)

type observer struct {
	machine
	pending error
	began   chan struct{}
	release chan struct{}
	builds  atomic.Int32
}

func (o *observer) CheckIdle(context.Context, string) error { return o.pending }

func (o *observer) Build(ctx context.Context, repo, oid string) (runner.Artifact, error) {
	if o.builds.Add(1) == 1 && o.began != nil {
		close(o.began)
		<-o.release
	}
	return o.machine.Build(ctx, repo, oid)
}

func interrupted(t *testing.T, d *observer, phase string) (app.Local, string) {
	t.Helper()
	l := app.Local{Root: filepath.Join(t.TempDir(), "state"), Repo: t.TempDir(), Executor: d}
	p := app.Plan{Objective: "fix", Base: "base", Candidate: "fix", Suite: check.Suite{Version: 1, Checks: []check.Probe{{ID: "out", Base: check.Output{Stdout: "null"}, Want: check.Output{Stdout: "[]"}}}}}
	s := app.Snapshot{Version: 1, ID: "1234567890abcdef1234567890abcdef", State: phase, Seq: 1, Revision: 1, Repo: l.Repo, Plan: p}
	if phase == "validating" {
		proposal, err := l.Propose(t.Context(), p)
		if err != nil {
			t.Fatal(err)
		}
		s, err = l.Apply(t.Context(), proposal.ID, "approve", 1, proposal.Digest)
		if err != nil {
			t.Fatal(err)
		}
		s.Seq++
		s.State = phase
		d.builds.Store(0)
	}
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	if s.Seq == 1 {
		err = store.Create(t.Context(), l.Root, s.ID, b)
	} else {
		err = store.Commit(t.Context(), l.Root, s.ID, s.Seq-1, b)
	}
	if err != nil {
		t.Fatal(err)
	}
	return l, s.ID
}

func TestResumeInterrupted(t *testing.T) {
	for phase, want := range map[string]string{"reproducing": "awaiting_decision", "validating": "awaiting_review"} {
		t.Run(phase, func(t *testing.T) {
			d := &observer{machine: machine{output: "[]"}}
			l, id := interrupted(t, d, phase)
			for _, why := range []string{"unknown container state", "leftover 123abc"} {
				d.pending = errors.New(why)
				s, err := l.Apply(t.Context(), id, "resume", 0, "")
				if err != nil || s.State != "blocked" || !strings.Contains(s.Blocker, why) || d.builds.Load() != 0 {
					t.Fatalf("reconciliation: %+v %v", s, err)
				}
			}
			d.pending = nil
			s, err := l.Apply(t.Context(), id, "resume", 0, "")
			if err != nil || s.State != want || d.builds.Load() != 1 {
				t.Fatalf("recovery: %+v %v", s, err)
			}
			if _, err := l.Apply(t.Context(), id, "resume", 0, ""); err == nil || d.builds.Load() != 1 {
				t.Fatal("replayed a completed observation")
			}
		})
	}
}

func TestResumeExcludesWriter(t *testing.T) {
	d := &observer{began: make(chan struct{}), release: make(chan struct{})}
	l, id := interrupted(t, d, "reproducing")
	done := make(chan error, 1)
	go func() { _, err := l.Apply(t.Context(), id, "resume", 0, ""); done <- err }()
	select {
	case err := <-done:
		t.Fatalf("resume ended early: %v", err)
	case <-d.began:
	}
	s, err := l.Apply(t.Context(), id, "status", 0, "")
	if err != nil || s.State != "reproducing" {
		t.Errorf("read unavailable: %v", err)
	}
	_, err = l.Apply(t.Context(), id, "resume", 0, "")
	close(d.release)
	if err == nil || d.builds.Load() != 1 {
		t.Errorf("second writer admitted: %v", err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

type partial struct{ machine }

func (d *partial) Run(ctx context.Context, a runner.Artifact, args []string, stdin []byte) (runner.Result, error) {
	if a.Commit == "fix" && string(stdin) == "second" {
		return runner.Result{}, errors.New("DO NOT SHOW")
	}
	return d.machine.Run(ctx, a, args, stdin)
}

func TestPartialFailureSurvivesBlock(t *testing.T) {
	l := app.Local{Root: filepath.Join(t.TempDir(), "state"), Repo: t.TempDir(), Executor: &partial{}}
	p := app.Plan{Objective: "fix", Base: "base", Candidate: "fix", Suite: check.Suite{Version: 1, Checks: []check.Probe{
		{ID: "first", Base: check.Output{Stdout: "null"}, Want: check.Output{Stdout: "[]"}},
		{ID: "next", Stdin: "second", Base: check.Output{Stdout: "null"}, Want: check.Output{Stdout: "[]"}},
	}}}
	ctx := t.Context()
	s, err := l.Propose(ctx, p)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := l.Apply(ctx, s.ID, "approve", 1, s.Digest); err != nil {
		t.Fatal(err)
	}
	got, err := l.Apply(ctx, s.ID, "run", 0, "")
	if err != nil || got.State != "refuted" || len(got.Failures) != 1 || got.Failures[0] != "first" || got.After == nil || got.Blocker == "" || strings.Contains(got.Blocker, "DO NOT SHOW") {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestUncertainModelEffect(t *testing.T) {
	for _, phase := range []string{"implementing", "reviewing"} {
		d := &observer{}
		l, id := interrupted(t, d, phase)
		s, err := l.Apply(t.Context(), id, "resume", 0, "")
		if err != nil || s.State != "needs_attention" || !strings.Contains(s.Blocker, "new proposal") || d.builds.Load() != 0 {
			t.Fatalf("%s: %q %q %v", phase, s.State, s.Blocker, err)
		}
	}
}
