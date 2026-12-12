package main

import (
	"strings"
	"testing"
)

func TestMissionShadow(t *testing.T) {
	out, _, err := executeCommand("mission", "shadow", "--help")
	if err != nil || !strings.Contains(out, "--digest") {
		t.Fatal(out, err)
	}
	if _, _, err := executeCommand("mission", "shadow", "--file", "x", "--file", "y"); err == nil {
		t.Fatal("duplicate input")
	}
}
