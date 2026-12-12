package main

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type failedMissionOutput struct{}

func (failedMissionOutput) Write([]byte) (int, error) { return 0, io.ErrClosedPipe }
func TestMissionReplayRoot(t *testing.T) {
	dir := t.TempDir()
	good := filepath.Join(dir, "good,case")
	bad := filepath.Join(dir, "bad")
	blocked := filepath.Join(dir, "blocked")
	const input = `{"version":1,"risk":"ordinary","candidate":"c","profiles":[{"id":"a","family":"a","roles":["implement"],"rank":9},{"id":"b","family":"b","roles":["review"],"rank":1}],"required":["ok"],"observations":[{"check":"ok","candidate":"c","actor":"runner","outcome":"pass"},{"check":"review","candidate":"c","actor":"b","outcome":"pass"}]}`
	for name, data := range map[string]string{good: input, blocked: strings.Replace(input, "pass", "fail", 1), bad: "{}"} {
		if err := os.WriteFile(name, []byte(data), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	out, _, err := executeCommand("mission", "replay", "--file", good)
	if err != nil || out != `{"version":1,"simulation":true,"author":"a","reviewer":"b","verdict":"would_pass","reasons":[]}`+"\n" {
		t.Fatalf("got %q %v", out, err)
	}
	out, _, err = executeCommand("mission", "replay", "--file", bad)
	if err == nil || out != "" || !strings.Contains(err.Error(), "invalid_case") {
		t.Fatalf("invalid: %q %v", out, err)
	}
	for _, args := range [][]string{{}, {"--file", good, "extra"}, {"--file", good, "--file", blocked}, {"--file=" + blocked, "--file", good}, {"--file", good, "--file", good}, {"--file", dir, "--file", good}} {
		cmd := missionReplayCommand(func(string) ([]byte, error) { t.Fatal("read input before checking flags"); return nil, nil })
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(args)
		cmd.SilenceUsage = true
		if err := cmd.Execute(); err == nil || buf.Len() != 0 {
			t.Fatalf("%v: %q %v", args, buf.String(), err)
		}
	}
	root := newRootCmd()
	root.SetArgs([]string{"mission", "replay", "--file", good})
	root.SetOut(failedMissionOutput{})
	if err := root.Execute(); !errors.Is(err, io.ErrClosedPipe) {
		t.Fatalf("write failure: %v", err)
	}
}
