package main

import (
	"strings"
	"testing"
)

func TestMissionQualification(t *testing.T) {
	for _, sub := range []string{"freeze", "assess"} {
		out, _, err := executeCommand("mission", "qualify", sub, "--help")
		if err != nil || !strings.Contains(out, "--manifest") {
			t.Fatal(out, err)
		}
		if _, _, err := executeCommand("mission", "qualify", sub); err == nil {
			t.Fatal("accepted no input")
		}
	}
}
