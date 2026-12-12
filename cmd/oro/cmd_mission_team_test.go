package main

import (
	"strings"
	"testing"
)

func TestMissionTeamCLI(t *testing.T) {
	for _, action := range []string{"plan", "run", "status"} {
		out, _, err := executeCommand("mission", "team", action, "--help")
		if err != nil || !strings.Contains(out, "team "+action) {
			t.Fatal(action, out, err)
		}
		if _, _, err := executeCommand("mission", "team", action); err == nil {
			t.Fatalf("accepted missing inputs for %s", action)
		}
	}
}
