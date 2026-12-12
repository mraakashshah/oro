package app_test

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/policy"
)

func TestShadow(t *testing.T) {
	repo := t.TempDir()
	git := func(args ...string) string {
		c := exec.CommandContext(t.Context(), "git", args...)
		c.Dir = repo
		b, err := c.CombinedOutput()
		if err != nil {
			t.Fatal(err, string(b))
		}
		return strings.TrimSpace(string(b))
	}
	git("init", "--template=")
	for name, src := range map[string]string{"go.mod": "module demo\n", "main.go": "package main\nfunc main(){}"} {
		if err := os.WriteFile(filepath.Join(repo, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git("add", ".")
	git("-c", "user.name=test", "-c", "user.email=test@localhost", "commit", "-qm", "fixture")
	base := git("rev-parse", "HEAD")
	d := t.TempDir()
	t.Setenv("PATH", d+":"+os.Getenv("PATH"))
	const edit = `[{"path":"main.go","source":"package main\nfunc main(){println(1)}"}]`
	script := `#!/bin/sh
input=$(cat)
case "$input" in *secret*) exit 2;;esac
case "$input" in
 *Independently*"NO regression"*) role=review;;
 *Independently*) exit 3;;
 *) role=edit;;
esac
case "$role-${10}" in
`
	for _, a := range []string{policy.Sonnet, policy.Opus} {
		verdict := "YES"
		if a == policy.Sonnet {
			verdict = "NO regression"
		}
		for role, v := range map[string]string{"edit": edit, "review": verdict} {
			script += role + "-" + a + ") cat <<'END'\n" + fixtureModel(a, a+role, v) + "END\n;;\n"
		}
	}
	cli := filepath.Join(d, "claude")
	if err := os.WriteFile(cli, []byte(script+"esac\n"), 0700); err != nil {
		t.Fatal(err)
	}
	l := app.Local{Root: filepath.Join(t.TempDir(), "private"), Repo: repo, Executor: &filesMachine{base: base}}
	issue := `{"family":"one","objective":"print one","base":"` + base + `","files":["main.go"],"checks":[{"id":"secret","args":[],"stdin":"","base":{"exit":0,"stdout":"before","stderr":""},"want":{"exit":0,"stdout":"after","stderr":""}}]}`
	manifest := func(cases string) []byte {
		return []byte(`{"context":"lab","image":"sha256:` + strings.Repeat("a", 64) + `","cases":[` + cases + `]}`)
	}
	ctx := t.Context()
	if _, err := l.Shadow(ctx, manifest(issue+","+issue), ""); err == nil {
		t.Fatal("duplicate")
	}
	plan, err := l.Shadow(ctx, manifest(issue), "")
	if err != nil || plan.Digest == "" || plan.Cohort != nil {
		t.Fatal(plan, err)
	}
	if _, err := l.Shadow(ctx, manifest(strings.Replace(issue, "print one", "print two", 1)), plan.Digest); err == nil {
		t.Fatal("stale")
	}
	r, err := l.Shadow(ctx, manifest(issue), plan.Digest)
	if err != nil || r.Cohort == nil || len(r.Runs) != 2 || r.Cohort.Pairs[0].Sonnet != "pass" || r.Cohort.Pairs[0].Opus != "fail" {
		t.Fatal(r, err)
	}
	if _, err := l.Apply(ctx, r.Runs[0].ID, "status", 0, ""); err == nil {
		t.Fatal("visible in production")
	}
	data, _ := json.Marshal(r)
	if strings.Count(string(data), `"review_finding":"regression"`) != 1 {
		t.Fatal("missing or misattributed review finding", string(data))
	}
	if strings.Contains(string(data), "secret") {
		t.Fatal("disclosed tests")
	}
	if _, err := l.Shadow(ctx, manifest(issue), plan.Digest); err == nil {
		t.Fatal("duplicate dispatch")
	}
	if err := os.WriteFile(cli, []byte("#!/bin/sh\nexit 1\n"), 0700); err != nil {
		t.Fatal(err)
	}
	input := manifest(strings.Replace(issue, "one", "other", 1))
	plan, err = l.Shadow(ctx, input, "")
	if err != nil {
		t.Fatal(err)
	}
	r, err = l.Shadow(ctx, input, plan.Digest)
	if err == nil || r.Cohort != nil || len(r.Runs) != 2 {
		t.Fatal("counted outage")
	}
}
