package team_test

import (
	"encoding/json"
	"strings"
	"testing"

	"oro/internal/mission/check"
	"oro/internal/mission/team"
)

func probe(id, want string) check.Probe {
	return check.Probe{ID: id, Args: []string{id}, Want: check.Output{Stdout: want}}
}

func example() team.Spec {
	return team.Spec{Version: 1, Objective: "Format both fields", Base: strings.Repeat("1", 40), Context: "lab", Image: "sha256:" + strings.Repeat("2", 64),
		Tasks: []team.Task{
			{ID: "right", Objective: "fix right", Files: []string{"right.go"}, Needs: []string{}, Checks: []check.Probe{probe("right", "b")}},
			{ID: "left", Objective: "fix left", Files: []string{"left.go"}, Needs: []string{}, Checks: []check.Probe{probe("left", "a")}},
		}, Joint: []check.Probe{}, Decisions: []team.Decision{{Question: "Separator?", Options: []team.Option{
			{ID: "space", Claim: "use one space", Probe: probe("pair", "a b")},
			{ID: "comma", Claim: "use one comma", Probe: probe("pair", "a,b")},
		}}}}
}

func encoded(t *testing.T, s team.Spec) []byte {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDiscovery(t *testing.T) {
	s := example()
	plan, err := team.Plan("repo", encoded(t, s))
	if err != nil || plan.State != "awaiting_decision" || plan.Digest != "" || len(plan.Questions) != 1 {
		t.Fatal(plan, err)
	}
	s.Decisions[0].Answer = "comma"
	a, err := team.Plan("repo", encoded(t, s))
	if err != nil || a.State != "awaiting_approval" || a.Claims[0] != "use one comma" || len(a.Waves) != 1 || a.Waves[0][0] != "left" || a.Checks[2] != "pair" {
		t.Fatal(a, err)
	}
	s.Decisions[0].Answer = "space"
	b, err := team.Plan("repo", encoded(t, s))
	if err != nil || b.Digest == a.Digest || b.Claims[0] != "use one space" {
		t.Fatal(b, err)
	}
	s.Tasks[1].Needs = []string{"right"}
	c, err := team.Plan("repo", encoded(t, s))
	if err != nil || len(c.Waves) != 2 || c.Waves[0][0] != "right" {
		t.Fatal(c, err)
	}
}

func TestInvalidGraph(t *testing.T) {
	for _, mutate := range []func(*team.Spec){
		func(s *team.Spec) { s.Tasks[1].Needs = []string{"missing"} },
		func(s *team.Spec) { s.Tasks[1].Needs = []string{"right"}; s.Tasks[0].Needs = []string{"left"} },
		func(s *team.Spec) { s.Tasks[1].Files = s.Tasks[0].Files },
		func(s *team.Spec) { s.Tasks[1].Files = []string{"../escape.go"} },
		func(s *team.Spec) { s.Tasks[1].Files = []string{"main_test.go"} },
		func(s *team.Spec) { s.Decisions[0].Answer = "unknown" },
		func(s *team.Spec) { s.Decisions = []team.Decision{} },
		func(s *team.Spec) { s.Decisions[0].Options[0].Probe = s.Tasks[1].Checks[0] },
	} {
		s := example()
		s.Decisions[0].Answer = "space"
		mutate(&s)
		if p, err := team.Plan("repo", encoded(t, s)); err == nil {
			t.Fatal("accepted invalid plan", p)
		}
	}
}

func TestFreezeTeamRoles(t *testing.T) {
	s := example()
	s.Decisions[0].Answer = "space"
	p, err := team.Plan("repo", encoded(t, s))
	if err != nil || p.IntegrationReviewer != "claude-opus-5-5" || p.Routes["left"].Route.Author != "claude-sonnet-5-5" {
		t.Fatal(p, err)
	}
	s.Tasks[1].Files = append(s.Tasks[1].Files, "extra.go")
	if _, err = team.Plan("repo", encoded(t, s)); err == nil {
		t.Fatal("all available reviewers also contributed")
	}
	s.Tasks[1].Candidate = strings.Repeat("a", 40)
	p, err = team.Plan("repo", encoded(t, s))
	if err != nil || p.IntegrationReviewer != "" {
		t.Fatal("unknown author should require external review", p, err)
	}
}
