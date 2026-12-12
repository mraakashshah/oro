package main

import (
	"strings"
	"testing"
)

func TestMissionPublishUsage(t *testing.T) {
	out, _, err := executeCommand("mission", "publish", "--help")
	if err != nil || !strings.Contains(out, "--grant") {
		t.Fatalf("missing publish grant flag %s %v", out, err)
	}
	for _, args := range [][]string{{"mission", "publish", "id"}, {"mission", "publish", "id", "--grant", "first", "--grant", "second"}} {
		if _, _, err := executeCommand(args...); err == nil || !strings.Contains(err.Error(), "exactly one --grant") {
			t.Fatal(err)
		}
	}
}
