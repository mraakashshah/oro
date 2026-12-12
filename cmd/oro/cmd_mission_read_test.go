package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/unix"
)

func TestMissionReplayFile(t *testing.T) {
	dir := t.TempDir()
	name := filepath.Join(dir, "case.json")
	for _, path := range []string{dir, name, "-", "https://example.invalid"} {
		if _, err := readReplayCase(path); err == nil || !strings.Contains(err.Error(), "case_io") {
			t.Fatalf("read %q: %v", path, err)
		}
	}
	for _, n := range []int{65536, 65537} {
		if err := os.WriteFile(name, make([]byte, n), 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := readReplayCase(name)
		if n == 65536 && (err != nil || len(got) != n) {
			t.Fatalf("boundary: %d %v", len(got), err)
		}
		if n > 65536 && (err == nil || !strings.Contains(err.Error(), "invalid_case")) {
			t.Fatalf("oversized: %v", err)
		}
	}
	if err := os.Rename(name, name+".old"); err != nil {
		t.Fatal(err)
	}
	if err := unix.Mkfifo(name, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readReplayCase(name); err == nil || !strings.Contains(err.Error(), "case_io") {
		t.Fatalf("FIFO: %v", err)
	}
}
