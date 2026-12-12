package main

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
	"oro/internal/mission/store"
)

func TestMissionLocalUsage(t *testing.T) {
	for _, tc := range []struct {
		args []string
		want string
	}{
		{[]string{"build", "--help"}, "--candidate"},
		{[]string{"mission", "approve", "--help"}, "--digest"},
		{[]string{"mission", "run", "--help"}, "mission run"},
		{[]string{"mission", "status", "--help"}, "mission status"},
	} {
		out, _, err := executeCommand(tc.args...)
		if err != nil || !strings.Contains(out, tc.want) {
			t.Fatalf("%q: %s %v", tc.args, out, err)
		}
	}
	if _, _, err := executeCommand("build", "objective"); err == nil {
		t.Fatal("missing proposal inputs accepted")
	}
}

func TestMissionPrivateRoot(t *testing.T) {
	home := t.TempDir()
	t.Setenv("ORO_HOME", home)
	if err := os.Symlink(t.TempDir(), filepath.Join(home, "missions")); err != nil {
		t.Fatal(err)
	}
	if _, err := localMission(); err == nil {
		t.Fatal("accepted redirected mission directory")
	}
}

func TestMissionPrivateOutput(t *testing.T) {
	var out bytes.Buffer
	c := newMissionCmd()
	c.SetOut(&out)
	s := app.Snapshot{Plan: app.Plan{Suite: check.Suite{Checks: []check.Probe{{ID: "one", Stdin: "secret"}}}}}
	if err := missionResponse(c, s, nil); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "secret") {
		t.Fatal("private probe in CLI response")
	}
}

func TestMissionAuthorScope(t *testing.T) {
	out, _, err := executeCommand("build", "--help")
	if err != nil || !strings.Contains(out, "--generate-main") || !strings.Contains(out, "Claude") {
		t.Fatalf("missing model disclosure: %s %v", out, err)
	}
	_, _, err = executeCommand("build", "objective", "--generate-main", "--candidate", strings.Repeat("a", 40), "--base", strings.Repeat("b", 40), "--checks", "case", "--context", "ctx", "--image", "image")
	if err == nil || !strings.Contains(err.Error(), "choose exactly one") {
		t.Fatalf("mixed source modes: %v", err)
	}
}

func TestMissionLiveRouting(t *testing.T) {
	for _, args := range [][]string{{"build", "--help"}, {"mission", "pause", "--help"}, {"mission", "cancel", "--help"}} {
		out, _, err := executeCommand(args...)
		if err != nil || args[0] == "build" && (!strings.Contains(out, "--generate-files") || !strings.Contains(out, "--cohort")) {
			t.Fatal(out, err)
		}
	}
	for _, args := range [][]string{{"--generate-main", "--generate-files", "main.go"}, {"--generate-main", "--risk", "high"}, {"--generate-files", ""}, {"--candidate", "fix", "--cohort", "private"}} {
		if _, _, err := executeCommand(append([]string{"build", "fix"}, args...)...); err == nil {
			t.Fatal(args)
		}
	}
}

func TestMissionReviseUsage(t *testing.T) {
	out, _, err := executeCommand("build", "--help")
	if err != nil || !strings.Contains(out, "--revise") {
		t.Fatal(out, err)
	}
	for _, flag := range []string{"--revise", "--digest", "--revision"} {
		if _, _, err = executeCommand("build", "fix", flag, "1"); err == nil || !strings.Contains(err.Error(), "--revise") {
			t.Fatal(flag, err)
		}
	}
}

func TestMissionRepairUsage(t *testing.T) {
	out, _, err := executeCommand("build", "--help")
	if err != nil || !strings.Contains(out, "--repair") {
		t.Fatal(out, err)
	}
	if _, _, err = executeCommand("build", "fix", "--candidate", "external", "--repair"); err == nil || !strings.Contains(err.Error(), "model settings") {
		t.Fatal(err)
	}
}

func TestMissionDeliveryStatus(t *testing.T) {
	t.Setenv("ORO_HOME", t.TempDir())
	l, err := localMission()
	if err != nil {
		t.Fatal(err)
	}
	id := strings.Repeat("1", 32)
	b, err := json.Marshal(app.Snapshot{Version: 1, Seq: 1, ID: id, Repo: l.Repo, State: "cancelled"})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Create(t.Context(), l.Root, id, b); err != nil {
		t.Fatal(err)
	}
	if err := store.Create(t.Context(), filepath.Join(l.Root, id, "delivery"), id, []byte(`{"phase":"stopped","url":"https://github.com/test/example/pull/5","secret":true}`)); err != nil {
		t.Fatal(err)
	}
	out, _, err := executeCommand("mission", "status", id)
	if err != nil || !strings.Contains(out, "https://github.com/test/example/pull/5") || !strings.Contains(out, "stopped") || strings.Contains(out, "secret") {
		t.Fatal(out, err)
	}
}

func TestMissionFindings(t *testing.T) {
	s := app.Snapshot{Plan: app.Plan{Suite: check.Suite{Checks: []check.Probe{{ID: "empty", Stdin: "secret", Want: check.Output{Exit: 0}}}}},
		Before: check.Evidence{Results: map[string]check.Result{"empty": {Stdout: "original"}}}}
	for _, tc := range []struct {
		result check.Result
		reason string
	}{
		{check.Result{Stdout: "original"}, "unchanged_behavior"},
		{check.Result{Exit: 2}, "unexpected_exit"},
		{check.Result{Stdout: "other"}, "output_mismatch"},
	} {
		s.After = &check.Evidence{Failures: []string{"empty"}, Results: map[string]check.Result{"empty": tc.result}}
		var b bytes.Buffer
		cmd := newMissionCmd()
		cmd.SetOut(&b)
		if err := missionResponse(cmd, s, nil); err != nil || strings.Contains(b.String(), "secret") || !strings.Contains(b.String(), tc.reason) {
			t.Fatal(tc.reason, err)
		}
	}
}
