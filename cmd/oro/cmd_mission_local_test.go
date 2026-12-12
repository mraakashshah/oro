package main

import (
	"strings"
	"testing"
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
