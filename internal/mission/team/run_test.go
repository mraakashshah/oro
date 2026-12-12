package team_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/app"
	"oro/internal/mission/team"
)

func git(t *testing.T, repo string, args ...string) string {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = repo
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1"}
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v: %v: %s", args, err, b)
	}
	return strings.TrimSpace(string(b))
}

func fixture(t *testing.T) (app.Local, team.Spec) {
	t.Helper()
	l := app.Local{Root: filepath.Join(t.TempDir(), "teams"), Repo: t.TempDir()}
	s := example()
	s.Context = os.Getenv("ORO_MISSION_TEST_CONTEXT")
	s.Image = os.Getenv("ORO_MISSION_TEST_IMAGE")
	if s.Context == "" && s.Image == "" {
		t.Skip("set Docker lab environment")
	}
	write := func(name, body string) {
		if err := os.WriteFile(filepath.Join(l.Repo, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	commit := func() string {
		git(t, l.Repo, "add", ".")
		git(t, l.Repo, "-c", "user.name=Oro", "-c", "user.email=lab@example.org", "commit", "-qm", "fixture")
		return git(t, l.Repo, "rev-parse", "HEAD")
	}
	git(t, l.Repo, "init", "-q")
	write("go.mod", "module demo\n\ngo 1.23\n")
	write("main.go", `package main
import ("os";"fmt")
func main(){switch os.Args[1]{case "left":fmt.Print(left);case "right":fmt.Print(right);case "pair":if left!="" && right!=""{fmt.Print(left+","+right)}}}
`)
	write("main_test.go", `package main
import "testing"
func TestLeft(t *testing.T){if len(left)>1{t.Fail()}}
`)
	write("left.go", "package main\nconst left=\"\"\n")
	write("right.go", "package main\nconst right=\"\"\n")
	s.Base = commit()
	write("left.go", "package main\nconst left=\"a\"\n")
	s.Tasks[1].Candidate = commit()
	git(t, l.Repo, "switch", "--detach", s.Base)
	write("right.go", "package main\nconst right=\"b\"\n")
	s.Tasks[0].Candidate = commit()
	return l, s
}

func TestTeamIntegration(t *testing.T) {
	l, s := fixture(t)
	original := git(t, l.Repo, "status", "--porcelain", "--branch")
	for _, tc := range []struct{ answer, state string }{{"space", "refuted"}, {"comma", "awaiting_review"}} {
		s.Decisions[0].Answer = tc.answer
		b := encoded(t, s)
		plan, err := team.Plan(l.Repo, b)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := team.Run(t.Context(), l, b, "stale"); err == nil {
			t.Fatal("accepted stale approval")
		}
		r, err := team.Run(t.Context(), l, b, plan.Digest)
		if err != nil || r.State != tc.state || len(r.Children) != 2 || r.Joint == nil {
			t.Fatal(r, err)
		}
		for _, c := range r.Children {
			if c.State != "awaiting_review" {
				t.Fatal(c)
			}
		}
		if tc.answer == "space" && strings.Join(r.Joint.Failures, ",") != "pair" {
			t.Fatal(r)
		}
		persisted, err := team.Status(t.Context(), l, plan.Digest)
		if err != nil || persisted.State != r.State {
			t.Fatal(persisted, err)
		}
		if _, err := team.Run(t.Context(), l, b, plan.Digest); err == nil {
			t.Fatal("duplicated execution")
		}
	}
	if got := git(t, l.Repo, "status", "--porcelain", "--branch"); got != original {
		t.Fatal(got)
	}
}
