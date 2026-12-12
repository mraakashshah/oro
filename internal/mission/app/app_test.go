package app_test

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
	"oro/internal/mission/runner"
)

type machine struct {
	output  string
	offline bool
}

func (m *machine) CheckIdle(context.Context, string) error { return nil }
func (m *machine) Build(_ context.Context, _, oid string) (runner.Artifact, error) {
	if m.offline {
		return runner.Artifact{}, errors.New("no daemon")
	}
	return runner.Artifact{Commit: oid, Tree: "tree", SHA256: "sha"}, nil
}
func (m *machine) Test(context.Context, string, string) error { return nil }
func (m *machine) Run(_ context.Context, a runner.Artifact, _ []string, _ []byte) (runner.Result, error) {
	if a.Commit == "base" {
		return runner.Result{Stdout: []byte("null")}, nil
	}
	return runner.Result{Stdout: []byte(m.output)}, nil
}

func TestLocalMission(t *testing.T) {
	for _, out := range []string{"[]", "null"} {
		t.Run(out, func(t *testing.T) {
			ctx := t.Context()
			d := &machine{output: out}
			op := app.Local{Root: filepath.Join(t.TempDir(), "missions"), Repo: t.TempDir(), Executor: d}
			plan := app.Plan{Objective: "empty arrays", Base: "base", Candidate: "fix", Suite: check.Suite{Version: 1, Checks: []check.Probe{{ID: "empty", Base: check.Output{Stdout: "null"}, Want: check.Output{Stdout: "[]"}}}}}
			m, err := op.Propose(ctx, plan)
			if err != nil || m.State != "awaiting_decision" || m.Digest == "" {
				t.Fatalf("%+v %v", m, err)
			}
			if _, err := op.Apply(ctx, m.ID, "run", 0, ""); err == nil {
				t.Fatal("approval bypassed")
			}
			if _, err := op.Apply(ctx, m.ID, "approve", 1, "wrong"); err == nil {
				t.Fatal("digest ignored")
			}
			if _, err := op.Apply(ctx, m.ID, "approve", 2, m.Digest); err == nil {
				t.Fatal("revision ignored")
			}
			if _, err := op.Apply(ctx, m.ID, "approve", 1, m.Digest); err != nil {
				t.Fatal(err)
			}
			d.offline = true
			got, err := op.Apply(ctx, m.ID, "run", 0, "")
			if err != nil || got.State != "blocked" {
				t.Fatalf("%+v %v", got, err)
			}
			d.offline = false
			got, err = op.Apply(ctx, m.ID, "resume", 0, "")
			if err != nil {
				t.Fatal(err)
			}
			if out == "[]" && got.State != "awaiting_review" || out == "null" && (got.State != "refuted" || len(got.Failures) != 1) {
				t.Fatalf("%+v", got)
			}
			if got.State == "refuted" {
				d.output = "[]"
				if _, err := op.Apply(ctx, m.ID, "verify", 0, ""); err == nil {
					t.Fatal("refutation was cleared by retry")
				}
			}
			read, err := op.Apply(ctx, m.ID, "status", 0, "")
			if err != nil || read.Seq != got.Seq || read.State != got.State {
				t.Fatal(read, err)
			}
			if _, err := op.Apply(ctx, m.ID, "approve", 1, m.Digest); err == nil {
				t.Fatal("duplicate approval")
			}
		})
	}
}
