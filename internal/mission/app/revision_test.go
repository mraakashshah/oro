package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
)

func proposed(t *testing.T) (app.Local, app.Snapshot) {
	t.Helper()
	l := app.Local{Root: filepath.Join(t.TempDir(), "state"), Repo: t.TempDir(), Executor: &machine{output: "[]"}}
	p := app.Plan{Objective: "empty arrays", Base: "base", Candidate: "fix", Suite: check.Suite{Version: 1, Checks: []check.Probe{{ID: "empty", Base: check.Output{Stdout: "null"}, Want: check.Output{Stdout: "[]"}}}}}
	s, err := l.Propose(t.Context(), p)
	if err != nil {
		t.Fatal(err)
	}
	return l, s
}

func TestReviseSupersedes(t *testing.T) {
	l, first := proposed(t)
	ctx := t.Context()
	p := first.Plan
	if _, err := l.Revise(ctx, first.ID, 1, first.Digest, p); err == nil {
		t.Fatal("same premise accepted")
	}
	if _, err := l.Apply(ctx, first.ID, "approve", 1, first.Digest); err != nil {
		t.Fatal(err)
	}
	s, err := l.Apply(ctx, first.ID, "run", 0, "")
	if err != nil || s.After == nil {
		t.Fatal(s, err)
	}
	p.Objective = "empty arrays and stable ordering"
	next, err := l.Revise(ctx, s.ID, 1, s.Digest, p)
	if err != nil || next.State != "awaiting_decision" || next.Parent != s.Digest || next.Digest == s.Digest || next.ID != s.ID || next.Seq != s.Seq+2 || next.Generation <= s.Generation || next.Revision != 2 || next.After != nil || next.Before.Commit != p.Base {
		t.Fatal(next, err)
	}
	if s.CandidateDir(l.Root) == next.CandidateDir(l.Root) {
		t.Fatal("candidate reused")
	}
	if _, err = l.Apply(ctx, s.ID, "run", 0, ""); err == nil {
		t.Fatal("old approval reused")
	}
	if _, err = l.Apply(ctx, s.ID, "approve", 2, s.Digest); err == nil {
		t.Fatal("old digest accepted")
	}
	if _, err = l.Revise(ctx, s.ID, 1, s.Digest, s.Plan); err == nil {
		t.Fatal("old revision accepted")
	}
	if _, err = l.Apply(ctx, s.ID, "approve", 2, next.Digest); err != nil {
		t.Fatal(err)
	}
}
func TestReviseRefusesUnsafeTransitions(t *testing.T) {
	for _, action := range []string{"pause", "cancel", "delivery", "wrong_digest", "wrong_revision", "invalid"} {
		t.Run(action, func(t *testing.T) {
			l, s := proposed(t)
			ctx := t.Context()
			p := s.Plan
			p.Objective = "changed"
			var err error
			rev, digest := s.Revision, s.Digest
			switch action {
			case "pause", "cancel":
				s, err = l.Apply(ctx, s.ID, action, 0, "")
			case "delivery":
				err = os.Mkdir(filepath.Join(l.Root, s.ID, "delivery"), 0700)
			case "wrong_digest":
				digest = "stale"
			case "wrong_revision":
				rev++
			case "invalid":
				p.Objective = ""
			}
			if err != nil {
				t.Fatal(err)
			}
			if _, err := l.Revise(ctx, s.ID, rev, digest, p); err == nil {
				t.Fatal("revision accepted")
			}
			got, err := l.Apply(ctx, s.ID, "status", 0, "")
			if err != nil || got.Seq != s.Seq {
				t.Fatal(got, err)
			}
		})
	}
}
