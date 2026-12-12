package main

import (
	"strings"
	"testing"
)

func TestMissionDiscover(t *testing.T) {
	out, _, err := executeCommand("mission", "discover", "--help")
	if err != nil || !strings.Contains(out, "--digest") {
		t.Fatal(out, err)
	}
	if _, _, err := executeCommand("mission", "discover", "--file", "x", "--file", "y"); err == nil {
		t.Fatal("duplicate input")
	}
}
