package app_test

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
	"oro/internal/mission/runner"
)

type filesMachine struct {
	machine
	base string
}

func (m *filesMachine) Run(_ context.Context, a runner.Artifact, _ []string, _ []byte) (runner.Result, error) {
	if a.Commit == m.base {
		return runner.Result{Stdout: []byte("before")}, nil
	}
	return runner.Result{Stdout: []byte("after")}, nil
}

func fixtureModel(model, session, text string) string {
	b, _ := json.Marshal(text)
	return fmt.Sprintf(`{"type":"system","subtype":"init","model":"%[1]s","session_id":"%[2]s","tools":[],"mcp_servers":[]}
{"type":"assistant","session_id":"%[2]s","message":{"model":"%[1]s","content":[{"type":"text","text":%[3]s}]}}
{"type":"result","subtype":"success","session_id":"%[2]s","is_error":false,"result":%[3]s,"modelUsage":{"%[1]s":{}}}
`, model, session, b)
}

func TestGenerateFiles(t *testing.T) {
	ctx := t.Context()
	repo := t.TempDir()
	git := func(args ...string) string {
		cmd := exec.CommandContext(ctx, "git", args...)
		cmd.Dir = repo
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("%v: %s", err, out)
		}
		return strings.TrimSpace(string(out))
	}
	git("init", "--template=")
	for name, value := range map[string]string{"main.go": "package main\n", "helper.go": "package main\nconst Old=1\n", "secret_test.go": "package main\n// PRIVATE", "go.mod": "module demo\n"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(value), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("-c", "user.name=test", "-c", "user.email=test@localhost", "commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	d := t.TempDir()
	t.Setenv("PATH", d+":"+os.Getenv("PATH"))
	route := app.OrdinaryRoute()
	route.Author, route.Reviewer = route.Reviewer, route.Author
	plan := app.Plan{Files: []string{"main.go", "helper.go"}, Route: &route, Objective: "fix", Base: base, Suite: check.Suite{Version: 1, Checks: []check.Probe{{ID: "probe", Base: check.Output{Stdout: "before"}, Want: check.Output{Stdout: "after"}}}}}
	op := app.Local{Root: filepath.Join(t.TempDir(), "missions"), Repo: repo, Executor: &filesMachine{base: base}}
	const edits = `[{"path":"main.go","source":"package main\nfunc main(){}"},{"path":"helper.go","source":"package main\nconst New=2"}]`
	for result, want := range map[string]string{edits: "reviewed_local", strings.Replace(edits, "helper.go", "secret_test.go", 1): "needs_attention", strings.Replace(edits, "helper.go", "main.go", 1): "needs_attention", strings.Replace(edits, `"path"`, `"path":"other.go","path"`, 1): "needs_attention"} {
		script := `#!/bin/sh
input=$(cat)
case "$input" in *PRIVATE*|*probe*) exit 2;; esac
case "${10}" in
` + route.Author + `)
case "$input" in *Old*) ;; *) exit 3;; esac
cat <<'END'
` + fixtureModel(route.Author, "a", result) + `END
;;
` + route.Reviewer + `)
case "$input" in *Old*New*"func main"*) ;; *) exit 4;; esac
cat <<'END'
` + fixtureModel(route.Reviewer, "b", "YES") + `END
;;
esac
`
		if err := os.WriteFile(filepath.Join(d, "claude"), []byte(script), 0o700); err != nil {
			t.Fatal(err)
		}
		proposal, err := op.Propose(ctx, plan)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := op.Apply(ctx, proposal.ID, "approve", 1, proposal.Digest); err != nil {
			t.Fatal(err)
		}
		got, err := op.Apply(ctx, proposal.ID, "run", 0, "")
		if err != nil || got.State != want {
			t.Fatalf("want %s got %s %s %v", want, got.State, got.Blocker, err)
		}
		if want == "reviewed_local" && (got.Generated.Author != route.Author || got.Generated.Reviewer != route.Reviewer || got.Generated.Commit != got.After.Commit) {
			t.Fatal("wrong approval binding")
		}
		if want == "reviewed_local" {
			verifyReplay(t, op, got)
		} else if _, err := op.Recheck(ctx, got.ID); err == nil {
			t.Fatal("unverified candidate admitted")
		}
		if want == "needs_attention" && got.Generated != nil {
			t.Fatal("sealed unauthorized edits")
		}
	}
}

func verifyReplay(t *testing.T, op app.Local, got app.Snapshot) {
	t.Helper()
	ctx := t.Context()
	replay, err := op.Recheck(ctx, got.ID)
	if err != nil || replay.Seq != got.Seq+2 {
		t.Fatal("valid proof failed", err)
	}
	drift := op
	drift.Executor = &machine{}
	if _, err := drift.Recheck(ctx, got.ID); err == nil {
		t.Fatal("changed behavior accepted")
	}
	stale, err := op.Apply(ctx, got.ID, "status", 0, "")
	if err != nil || stale.State != "refuted" || stale.After.Commit != got.After.Commit {
		t.Fatal("stale proof still valid", stale.State, err)
	}
}
