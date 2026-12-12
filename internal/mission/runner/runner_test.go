package runner_test

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/runner"
)

func git(t *testing.T, repo string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = repo
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "HOME=" + repo}
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, b)
	}
	return strings.TrimSpace(string(b))
}

func fixture(t *testing.T, patch string) (string, string) {
	t.Helper()
	repo := t.TempDir()
	if err := os.CopyFS(repo, os.DirFS("../testdata/catalog/base")); err != nil {
		t.Fatal(err)
	}
	git(t, repo, "init", "-q")
	if patch != "" {
		p, err := filepath.Abs("../testdata/catalog/" + patch + ".patch")
		if err != nil {
			t.Fatal(err)
		}
		git(t, repo, "apply", p)
	}
	return repo, commit(t, repo)
}

func commit(t *testing.T, repo string) string {
	t.Helper()
	git(t, repo, "add", ".")
	git(t, repo, "-c", "user.name=Lab", "-c", "user.email=lab@example.org", "commit", "-q", "-m", "fixture")
	return git(t, repo, "rev-parse", "HEAD")
}

func dockerLab(t *testing.T) runner.Docker {
	t.Helper()
	d := runner.Docker{Context: os.Getenv("ORO_MISSION_TEST_CONTEXT"), Image: os.Getenv("ORO_MISSION_TEST_IMAGE")}
	if d.Context == "" && d.Image == "" {
		t.Skip("Docker lab requires ORO_MISSION_TEST_CONTEXT and ORO_MISSION_TEST_IMAGE")
	}
	return d
}

func write(t *testing.T, path, stringValue string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(stringValue), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestCatalogLab(t *testing.T) {
	d := dockerLab(t)
	for _, variant := range []string{"", "correct", "alternative", "always-empty"} {
		t.Run("catalog-"+variant, func(t *testing.T) {
			repo, sha := fixture(t, variant)
			write(t, filepath.Join(repo, "main.go"), "dirty")
			write(t, filepath.Join(repo, "untracked.go"), "broken")
			write(t, filepath.Join(repo, ".gitignore"), "ignored.go")
			write(t, filepath.Join(repo, "ignored.go"), "broken")
			before := git(t, repo, "status", "--porcelain")
			a, err := d.Build(t.Context(), repo, sha)
			if err != nil {
				t.Fatal(err)
			}
			if a.Commit != sha || a.Tree != git(t, repo, "rev-parse", sha+"^{tree}") || a.SHA256 != fmt.Sprintf("%x", sha256.Sum256(a.Binary)) {
				t.Fatal("wrong build identity")
			}
			if git(t, repo, "status", "--porcelain") != before || git(t, repo, "rev-parse", "HEAD") != sha {
				t.Fatal("caller state changed")
			}
			if variant == "always-empty" {
				if err := d.Test(t.Context(), repo, sha); err != nil {
					t.Fatalf("control must pass repository tests: %v", err)
				}
			}
			checkCatalog(t, d, a, variant)
		})
	}
}

func checkCatalog(t *testing.T, d runner.Docker, a runner.Artifact, variant string) {
	t.Helper()
	const records = `[{"id":1,"name":"x\"y"},{"id":2,"name":"two"}]`
	wantFailure := map[string]string{"": "empty", "always-empty": "nonempty"}[variant]
	probes := []struct {
		name, args, in, out, stderr string
		code                        int
	}{
		{"empty", "list --format json", "[]", "[]\n", "", 0},
		{"nonempty", "list --format json", records, records + "\n", "", 0},
		{"table", "list", "[]", "ID\tNAME\n", "", 0},
		{"invalid", "list --format bogus", "[]", "", "unknown format\n", 2},
	}
	for _, p := range probes {
		r, err := d.Run(t.Context(), a, strings.Fields(p.args), []byte(p.in))
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s input=%s exit=%d stdout=%q stderr=%q", p.args, p.in, r.ExitCode, r.Stdout, r.Stderr)
		matches := func(expected string) bool {
			return string(r.Stdout) == expected && string(r.Stderr) == p.stderr && r.ExitCode == p.code
		}
		if matches(p.out) != (p.name != wantFailure) || matches("wrong control") {
			t.Errorf("wrong verdict on %s: want only %q refuted", p.name, wantFailure)
		}
		if p.name == wantFailure && !matches(map[string]string{"empty": "null\n", "nonempty": "[]\n"}[p.name]) {
			t.Error("expected a behavioral refutation, not a crash or a setup error")
		}
	}
}

func TestRejectUnpinned(t *testing.T) {
	repo, sha := fixture(t, "")
	d := runner.Docker{Context: "unused", Image: "golang:latest"}
	if _, err := d.Build(t.Context(), repo, sha); err == nil || !strings.Contains(err.Error(), "image") {
		t.Errorf("unpinned image: %v", err)
	}
	d.Image = "sha256:" + strings.Repeat("a", 64)
	if _, err := d.Build(t.Context(), repo, "HEAD"); err == nil || !strings.Contains(err.Error(), "commit") {
		t.Errorf("unpinned source: %v", err)
	}
	if _, err := d.Run(context.Background(), runner.Artifact{}, nil, nil); err == nil || !strings.Contains(err.Error(), "artifact") {
		t.Errorf("invalid artifact: %v", err)
	}
	if err := os.Symlink("main.go", filepath.Join(repo, "link.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := d.Build(t.Context(), repo, commit(t, repo)); err == nil || !strings.Contains(err.Error(), "source entry") {
		t.Errorf("symlink: %v", err)
	}
}

func TestSandboxControls(t *testing.T) {
	d := dockerLab(t)
	canary := filepath.Join(t.TempDir(), "host-only")
	write(t, canary, "canary")
	run := func(script string) (runner.Result, error) {
		data := []byte("#!/bin/sh\n" + script)
		a := runner.Artifact{SHA256: fmt.Sprintf("%x", sha256.Sum256(data)), Binary: data}
		return d.Run(t.Context(), a, []string{canary}, nil)
	}
	r, err := run(`if test -e "$1" || test -e /var/run/docker.sock; then exit 1; fi
if touch /probe 2>/dev/null; then exit 2; fi
echo '{"outcome":"pass"}'
echo denied >&2
exit 9`)
	if err != nil || r.ExitCode != 9 || string(r.Stderr) != "denied\n" || string(r.Stdout) != "{\"outcome\":\"pass\"}\n" {
		t.Fatalf("isolation or forged verdict handling: %+v %v", r, err)
	}
	if data, err := os.ReadFile(canary); err != nil || string(data) != "canary" {
		t.Fatal("host canary changed")
	}
	if _, err := run("head -c 65537 /dev/zero; exit 9"); err == nil {
		t.Fatal("accepted oversized output on nonzero exit")
	}
}

func TestRepositoryRequiresPass(t *testing.T) {
	d := dockerLab(t)
	repo, _ := fixture(t, "")
	write(t, filepath.Join(repo, "main_test.go"), "package main\n")
	if err := d.Test(t.Context(), repo, commit(t, repo)); err == nil || !strings.Contains(err.Error(), "no passing tests") {
		t.Fatalf("empty suite: %v", err)
	}
}

func TestNestedPackage(t *testing.T) {
	d := dockerLab(t)
	repo, _ := fixture(t, "")
	sub := filepath.Join(repo, "internal", "format")
	if err := os.MkdirAll(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(sub, "format.go"), "package format\n")
	base := commit(t, repo)
	if _, err := d.Build(t.Context(), repo, base); err != nil {
		t.Fatal(err)
	}
	if err := d.Test(t.Context(), repo, base); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(sub, "format_test.go"), "package format\nimport \"testing\"\nfunc TestRejected(t *testing.T){t.Fatal(\"broken package\")}\n")
	if err := d.Test(t.Context(), repo, commit(t, repo)); err == nil || !strings.Contains(err.Error(), "broken package") {
		t.Fatalf("nested failure missed: %v", err)
	}
}
