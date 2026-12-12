package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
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
