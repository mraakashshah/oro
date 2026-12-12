package app_test

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/candidate"
	"oro/internal/mission/check"
	"oro/internal/mission/runner"
)

type repairMachine struct{ machine }

func (m *repairMachine) Build(ctx context.Context, repo, oid string) (runner.Artifact, error) {
	tree, files, err := candidate.PinnedFiles(ctx, repo, oid)
	if err != nil {
		return runner.Artifact{}, fmt.Errorf("repair fixture: %w", err)
	}
	return runner.Artifact{Tree: tree, Commit: oid, Binary: []byte(files["main.go"])}, nil
}
func (m *repairMachine) Run(_ context.Context, a runner.Artifact, _ []string, _ []byte) (runner.Result, error) {
	text := "private-base"
	if strings.Contains(string(a.Binary), "Wrong") {
		text = "private-actual"
	}
	if strings.Contains(string(a.Binary), "Correct") {
		text = "private-want"
	}
	return runner.Result{Stdout: []byte(text)}, nil
}

func repairFixture(t *testing.T) (app.Local, app.Plan) {
	t.Helper()
	repo := t.TempDir()
	git := func(args ...string) string {
		c := exec.CommandContext(t.Context(), "git", args...)
		c.Dir = repo
		out, err := c.CombinedOutput()
		if err != nil {
			t.Fatalf("%s: %v", out, err)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "--template=")
	for name, s := range map[string]string{"main.go": "package main\nconst Base = 0\n", "go.mod": "module repair\n"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("-c", "user.name=Test", "-c", "user.email=test@localhost", "commit", "-qm", "base")
	r := app.OrdinaryRoute()
	return app.Local{Root: filepath.Join(t.TempDir(), "missions"), Repo: repo, Executor: &repairMachine{}}, app.Plan{Repair: true, Route: &r, Objective: "fix", Base: git("rev-parse", "HEAD"), Suite: check.Suite{Version: 1, Checks: []check.Probe{{ID: "private-id", Stdin: "private-input", Base: check.Output{Stdout: "private-base"}, Want: check.Output{Stdout: "private-want"}}}}}
}

func TestMissionBoundedRepair(t *testing.T) {
	l, p := repairFixture(t)
	const wrong = "package main\nconst Wrong = 1"
	const right = "package main\nconst Correct = 2"
	for _, tc := range []struct{ name, edit, session, state, calls string }{
		{"fixed", right, "second", "reviewed_local", "ABR"},
		{"disabled", right, "second", "refuted", "A"},
		{"repeated", wrong, "second", "needs_attention", "AB"},
		{"refuted", wrong + "0", "second", "refuted", "AB"},
		{"stale", right, "first", "needs_attention", "AB"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
			script := `#!/bin/sh
log="$(dirname "$0")/calls"
prompt=$(cat)
case "$prompt" in *private-*) exit 1;; esac
case "$prompt" in
 *Independently*)
 case "$prompt" in *Wrong*) exit 3;; esac
 printf R >> "$log"
 cat <<'END'
` + fixtureModel(p.Route.Reviewer, "review", "YES") + `END
 ;;
 *"standard output"*Wrong*)
 printf B >> "$log"
 cat <<'END'
` + fixtureModel(p.Route.Author, tc.session, tc.edit) + `END
 ;;
 *)
 printf A >> "$log"
 cat <<'END'
` + fixtureModel(p.Route.Author, "first", wrong) + `END
 ;;
esac
`
			if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			plan := p
			plan.Repair = tc.name != "disabled"
			ctx := t.Context()
			s, err := l.Propose(ctx, plan)
			if err != nil {
				t.Fatal(err)
			}
			if _, err = l.Apply(ctx, s.ID, "approve", 1, s.Digest); err != nil {
				t.Fatal(err)
			}
			s, err = l.Apply(ctx, s.ID, "run", 0, "")
			if err != nil || s.State != tc.state {
				t.Fatalf("state %s, reason %s, error %v", s.State, s.Blocker, err)
			}
			again, err := l.Apply(ctx, s.ID, "status", 0, "")
			if err != nil || again.Seq != s.Seq {
				t.Fatal("lost outcome", err)
			}
			if _, err = l.Apply(ctx, s.ID, "resume", 0, ""); err == nil {
				t.Fatal("unbounded rerun")
			}
			calls, err := os.ReadFile(filepath.Join(dir, "calls"))
			if err != nil || string(calls) != tc.calls {
				t.Fatal(string(calls), err)
			}
			if !plan.Repair {
				return
			}
			prior := again.FailedAttempt
			if prior == nil || len(prior.Signature) != 64 || prior.Evidence.Failures[0] != "private-id" || prior.Generated.Session != "first" {
				t.Fatal("missing evidence", prior)
			}
			if s.State == "reviewed_local" && (s.After.Tree == prior.Evidence.Tree || s.Generated.Directory != s.CandidateDir(l.Root) || s.Generated.Directory == prior.Generated.Directory || s.Generated.ReviewSession != "review") {
				t.Fatal("incorrect repair binding")
			}
		})
	}
	p.Route = nil
	p.Candidate = "externally-supplied"
	if _, err := l.Propose(t.Context(), p); err == nil {
		t.Fatal("repair of unapproved source")
	}
}
