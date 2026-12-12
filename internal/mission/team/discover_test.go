package team_test

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"oro/internal/mission/policy"
	"oro/internal/mission/team"
)

func discoverFixture(t *testing.T) (string, []byte) {
	t.Helper()
	repo := t.TempDir()
	git(t, repo, "init", "-q")
	for path, data := range map[string]string{"go.mod": "module discover\n", "left.go": "package main\nconst LEFT=1\n", "right.go": "package main\nconst RIGHT=1\n", "main.go": "package main\n// PRIVATE\n"} {
		if err := os.WriteFile(filepath.Join(repo, path), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	git(t, repo, "add", ".")
	git(t, repo, "-c", "user.name=Test", "-c", "user.email=test@example.org", "commit", "-qm", "original")
	return repo, discoveryJSON(t, map[string]any{"base": git(t, repo, "rev-parse", "HEAD"), "objective": "format fields", "requirements": []string{"left becomes a", "right becomes b"}, "exclusions": []string{"no spaces around letters"}, "files": []string{"left.go", "right.go"}, "context": "PRIVATE", "image": "sha256:" + strings.Repeat("1", 64)})
}

func envelope(model, session, answer string) string {
	b, _ := json.Marshal(answer)
	return fmt.Sprintf(`{"type":"system","subtype":"init","model":"%[1]s","session_id":"%[2]s","tools":[],"mcp_servers":[]}
{"type":"assistant","session_id":"%[2]s","message":{"model":"%[1]s","content":[{"type":"text","text":%[3]s}]}}
{"type":"result","subtype":"success","session_id":"%[2]s","is_error":false,"result":%[3]s,"modelUsage":{"%[1]s":{}}}
`, model, session, b)
}

func TestDiscover(t *testing.T) {
	repo, data := discoverFixture(t)
	dir := t.TempDir()
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	ctx := t.Context()
	p, err := team.Discover(ctx, repo, data, "")
	if err != nil || p.Digest == "" || p.State != "awaiting_disclosure" || len(p.Designs) != 0 {
		t.Fatal(p, err)
	}
	if _, err := team.Discover(ctx, repo, append(data, ' '), p.Digest); err == nil {
		t.Fatal("accepted stale approval")
	}
	s := example()
	first := string(discoveryJSON(t, map[string]any{"approach": "FIRST", "tasks": s.Tasks, "joint": s.Joint, "decisions": s.Decisions}))
	second := strings.Replace(strings.Replace(first, "FIRST", "SECOND", 1), "fix left", "adjust left", 1)
	for _, tc := range []struct{ second, session, choice, want string }{
		{second, "review", "2", "awaiting_owner_review"},
		{second, "review", "0", "needs_attention"},
		{second, "design1", "1", ""},
		{first, "review", "1", ""},
		{strings.Replace(second, "left.go", "main.go", 1), "review", "1", ""},
		{strings.Replace(second, `"answer":""`, `"answer":"comma"`, 1), "review", "1", ""},
		{strings.Replace(second, `"checks"`, `"hidden"`, 1), "review", "1", ""},
	} {
		script := `#!/bin/sh
input=$(cat)
case "$input" in Design*'Allowed paths: ["left.go","right.go"]'*) ;; Design*) exit 7;; esac
case "$input" in *PRIVATE*) exit 1;; esac
case "$input" in *LEFT*RIGHT*) ;; *) exit 2;; esac
case "${10}-$input" in
 claude-sonnet-5-5-*FIRST*) exit 3;;
 claude-sonnet-5-5-Design\ A*) cat <<'END'
` + envelope(policy.Sonnet, "design1", first) + `END
;;
 claude-sonnet-5-5-Design\ B*) cat <<'END'
` + envelope(policy.Sonnet, "design2", tc.second) + `END
;;
 claude-opus-5-5-*FIRST*SECOND*) cat <<'END'
` + envelope(policy.Opus, tc.session, `{"recommend":`+tc.choice+`,"reason":"scope"}`) + `END
;;
 *) exit 4;;
esac
`
		if err := os.WriteFile(filepath.Join(dir, "claude"), []byte(script), 0700); err != nil {
			t.Fatal(err)
		}
		got, err := team.Discover(ctx, repo, data, p.Digest)
		if (err != nil) != (tc.want == "") || got.State != tc.want {
			t.Fatalf("%s got %+v %v", tc.want, got, err)
		}
		if tc.want == "awaiting_owner_review" {
			spec := got.Designs[1].Spec
			if !strings.Contains(spec.Objective, "no spaces around letters") || spec.Context != "PRIVATE" || got.Critique.Recommend != 2 {
				t.Fatal(spec)
			}
			spec.Decisions[0].Answer = "comma"
			plan, err := team.Plan(repo, encoded(t, spec))
			if err != nil || plan.Digest == "" {
				t.Fatal(plan, err)
			}
		}
	}
}

func discoveryJSON(t *testing.T, m map[string]any) []byte {
	t.Helper()
	b, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
