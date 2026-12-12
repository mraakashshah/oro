package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/candidate"
)

func TestMissionProject(t *testing.T) {
	out, _, err := executeCommand("mission", "project-go", "--help")
	if err != nil || !strings.Contains(out, "--adapter") {
		t.Fatal("missing project-go", err)
	}
	root := t.TempDir()
	t.Chdir(root)
	t.Setenv("GIT_CONFIG_GLOBAL", "/dev/null")
	t.Setenv("GIT_CONFIG_NOSYSTEM", "1")
	git := func(args ...string) string {
		b, e := exec.CommandContext(t.Context(), "git", args...).CombinedOutput()
		if e != nil {
			t.Fatal(e, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "--template=")
	if err := os.Mkdir("demo", 0o700); err != nil {
		t.Fatal(err)
	}
	d := t.TempDir()
	adapter := filepath.Join(d, "adapter.go")
	for name, body := range map[string]string{"go.mod": "module fixture\n", "demo/example.go": "package demo\n", "README.md": "excluded", adapter: "package main\nfunc main(){}\n"} {
		if err := os.WriteFile(name, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("-c", "user.name=lab", "-c", "user.email=lab@example.org", "commit", "-qm", "base")
	base := git("rev-parse", "HEAD")
	args := []string{"mission", "project-go", "--base", base, "--package", "demo", "--adapter", adapter, "--output", filepath.Join(d, "fixture")}
	if _, _, err := executeCommand(append(args, "--base", base)...); err == nil {
		t.Fatal("ambiguous input")
	}
	out, _, err = executeCommand(args...)
	var projection candidate.Projection
	if err != nil || json.Unmarshal([]byte(out), &projection) != nil || projection.Source != base || len(projection.Files) != 3 || projection.Base == "" {
		t.Fatal(out, err)
	}
}
