package candidate_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/candidate"
)

func git(t *testing.T, repo string, args ...string) string {
	t.Helper()
	c := exec.CommandContext(t.Context(), "git", args...)
	c.Dir = repo
	c.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	b, err := c.CombinedOutput()
	if err != nil {
		t.Fatalf("%s: %v: %s", args, err, b)
	}
	return strings.TrimSuffix(string(b), "\n")
}

func write(t *testing.T, repo, name, value string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(repo, name), []byte(value), 0o600); err != nil {
		t.Fatal(err)
	}
}

func commit(t *testing.T, repo string) string {
	t.Helper()
	git(t, repo, "add", ".")
	git(t, repo, "-c", "user.name=fixture", "-c", "user.email=fixture@example.org", "commit", "-qm", "base")
	return git(t, repo, "rev-parse", "HEAD")
}

func fixture(t *testing.T) (string, string) {
	t.Helper()
	repo := t.TempDir()
	git(t, repo, "init", "--template=")
	write(t, repo, "go.mod", "module foo\n")
	commit(t, repo)
	write(t, repo, "main.go", "package main\n")
	write(t, repo, "main_test.go", "package main\n")
	return repo, commit(t, repo)
}

func TestSeal(t *testing.T) {
	ctx := t.Context()
	repo, base := fixture(t)
	write(t, repo, "main.go", "newer")
	commit(t, repo)
	write(t, repo, "main.go", "dirty")
	git(t, repo, "add", "main.go")
	write(t, repo, "main.go", "dirty again")
	write(t, repo, "note", "local")
	snapshot := func() string {
		return git(t, repo, "show-ref") + "\n" + git(t, repo, "ls-files", "-s") + "\n" + git(t, repo, "status", "--porcelain") + "\n" + git(t, repo, "hash-object", "main.go", "note") + "\n" + git(t, repo, "count-objects", "-v")
	}
	before := snapshot()
	got, err := candidate.Original(ctx, repo, base)
	if err != nil || got != "package main\n" {
		t.Fatalf("%q %v", got, err)
	}
	const source = "package main\nfunc main(){}\n\n"
	dst := filepath.Join(t.TempDir(), "candidate")
	t.Setenv("GIT_DIR", filepath.Join(repo, ".git"))
	id, err := candidate.Seal(ctx, repo, base, dst, source)
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, dst, "rev-parse", "HEAD", "HEAD^"); got != id+"\n"+base {
		t.Fatal(got)
	}
	if got := git(t, dst, "diff", "--name-only", base, id); got != "main.go" {
		t.Fatal(got)
	}
	if got := git(t, dst, "status", "--porcelain"); got != "" {
		t.Fatal(got)
	}
	if got, err := candidate.Original(ctx, dst, id); err != nil || got != source {
		t.Fatal(got, err)
	}
	git(t, dst, "fsck", "--full")
	if _, err := candidate.Seal(ctx, repo, base, dst, source); err == nil {
		t.Fatal("overwrote repository")
	}
	if got := snapshot(); got != before {
		t.Fatalf("changed caller\n%s\n%s", before, got)
	}
}

func TestReject(t *testing.T) {
	ctx := t.Context()
	repo, base := fixture(t)
	for _, bad := range []string{"HEAD", base[:12], base + "^", git(t, repo, "rev-parse", "HEAD^{tree}")} {
		if _, err := candidate.Original(ctx, repo, bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	for _, value := range []string{"", "package main\n", "\xff", strings.Repeat("x", 32769)} {
		if _, err := candidate.Seal(ctx, repo, base, filepath.Join(t.TempDir(), "dst"), value); err == nil {
			t.Fatalf("accepted invalid source of length %d", len(value))
		}
	}
	for _, value := range []string{"\xff", strings.Repeat("x", 32769)} {
		write(t, repo, "main.go", value)
		if _, err := candidate.Original(ctx, repo, commit(t, repo)); err == nil {
			t.Fatal("invalid original")
		}
	}
	write(t, repo, "main.go", "package main\n")
	if err := os.Symlink("main.go", filepath.Join(repo, "link.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := candidate.Original(ctx, repo, commit(t, repo)); err == nil {
		t.Fatal("symlink")
	}
}

func TestDestinationOutsideCaller(t *testing.T) {
	repo, base := fixture(t)
	for _, path := range []string{repo, filepath.Join(repo, ".git")} {
		if _, err := candidate.Seal(t.Context(), repo, base, filepath.Join(path, "unexpected"), "package main\nfunc main(){}"); err == nil {
			t.Fatal("wrote to caller")
		}
	}
}

func TestFiles(t *testing.T) {
	ctx := t.Context()
	repo, _ := fixture(t)
	if err := os.MkdirAll(filepath.Join(repo, "internal", "calc"), 0o700); err != nil {
		t.Fatal(err)
	}
	const nested = "internal/calc/calc.go"
	write(t, repo, nested, "package calc\n")
	base := commit(t, repo)
	write(t, repo, nested, "dirty")
	names := []string{"main.go", nested}
	files, err := candidate.OriginalFiles(ctx, repo, base, names)
	if err != nil || len(files) != 2 || files[nested] != "package calc\n" || files["main.go"] != "package main\n" {
		t.Fatalf("%v %v", files, err)
	}
	for _, invalid := range [][]string{nil, {"main.go", "main.go"}, {"go.mod"}, {"main_test.go"}, {"../main.go"}, {"other.go"}} {
		if _, err := candidate.OriginalFiles(ctx, repo, base, invalid); err == nil {
			t.Fatalf("exposed %v", invalid)
		}
	}
	dst := filepath.Join(t.TempDir(), "candidate")
	for _, invalid := range []map[string]string{nil, files, {"main_test.go": "package main\n"}, {"../main.go": "bad"}, {"new.go": "bad"}} {
		if _, err := candidate.SealFiles(ctx, repo, base, dst, invalid); err == nil {
			t.Fatalf("accepted %v", invalid)
		}
	}
	files[nested] += "const N = 7\n"
	files["main.go"] += "func main() {}\n"
	id, err := candidate.SealFiles(ctx, repo, base, dst, files)
	if err != nil {
		t.Fatal(err)
	}
	if got := git(t, dst, "diff", "--name-only", base, id); got != nested+"\nmain.go" {
		t.Fatal(got)
	}
	if git(t, dst, "rev-parse", "HEAD^") != base || git(t, dst, "show", "HEAD:"+nested) != "package calc\nconst N = 7" {
		t.Fatal("wrong nested commit")
	}
	git(t, dst, "fsck", "--full")
}
