package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMissionReplayBinary(t *testing.T) {
	data, err := os.ReadFile("../../internal/mission/policy/testdata/replay.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID         string
		Input      json.RawMessage
		Exit       int
		Stdout     string
		Diagnostic string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != 12 {
		t.Fatalf("got %d cases, want 12", len(cases))
	}

	binary := filepath.Join(t.TempDir(), "oro")
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	build := exec.CommandContext(ctx, "go", "build", "-o", binary, "./cmd/oro")
	build.Dir = "../.."
	build.Env = append(os.Environ(), "GOPROXY=off")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build oro: %v\n%s", err, out)
	}

	for _, c := range cases {
		t.Run(c.ID, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "case.json")
			if err := os.WriteFile(path, c.Input, 0o600); err != nil {
				t.Fatal(err)
			}
			exit, stdout, stderr := runMissionBinary(t, binary, "mission", "replay", "--file", path)
			if exit != c.Exit || stdout != c.Stdout {
				t.Errorf("exit %d, stdout %q, stderr %q, want exit %d, stdout %q", exit, stdout, stderr, c.Exit, c.Stdout)
			}
			if (c.Diagnostic == "" && stderr != "") || !strings.Contains(stderr, c.Diagnostic) {
				t.Errorf("stderr %q, expected diagnostic %q", stderr, c.Diagnostic)
			}
		})
	}

	exit, stdout, stderr := runMissionBinary(t, binary, "resume", "--help")
	if exit != 0 || !strings.Contains(stdout, "oro resume <task-id>") || stderr != "" {
		t.Errorf("task resume help: exit %d, stdout %q, stderr %q", exit, stdout, stderr)
	}
}

func runMissionBinary(t *testing.T, binary string, args ...string) (int, string, string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	home := t.TempDir()
	cmd := exec.CommandContext(ctx, binary, args...)
	cmd.Dir = home
	cmd.Env = []string{"HOME=" + home, "ORO_HOME=" + filepath.Join(home, ".oro"), "TMPDIR=" + home}
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	var exitErr *exec.ExitError
	if err := cmd.Run(); err != nil && (!errors.As(err, &exitErr) || ctx.Err() != nil || !exitErr.Exited()) {
		t.Fatalf("oro %v: %v, stderr %q", args, err, stderr.String())
	}
	entries, err := os.ReadDir(home)
	if err != nil || len(entries) != 0 {
		t.Fatalf("expected unchanged working directory and home, got %v, err %v", entries, err)
	}
	return cmd.ProcessState.ExitCode(), stdout.String(), stderr.String()
}
