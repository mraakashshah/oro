package policy_test

import (
	"reflect"
	"slices"
	"testing"

	"oro/internal/mission/policy"
)

func TestReplayNoBacktracking(t *testing.T) {
	c := policy.Case{Version: 1, Candidate: "c2", Risk: "high", Required: []string{"empty"}, Observations: []policy.Observation{}, Profiles: []policy.Profile{
		{ID: "editor", Family: "a", Rank: 9, Roles: []string{"implement", "review"}},
		{ID: "alternate", Family: "b", Rank: 8, Roles: []string{"implement"}},
		{ID: "peer", Family: "a", Rank: 7, Roles: []string{"review"}},
	}}
	want := policy.Report{Version: 1, Simulation: true, Author: "editor", Verdict: "blocked", Reasons: []string{"no_reviewer"}}
	for range 2 {
		if got := policy.Replay(c); !reflect.DeepEqual(got, want) {
			t.Fatalf("%+v want %+v", got, want)
		}
		slices.Reverse(c.Profiles)
	}
	c.Profiles[1].Rank = 10
	want.Author, want.Reviewer, want.Reasons = "alternate", "editor", []string{"missing:empty", "missing:review"}
	if got := policy.Replay(c); !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v want %+v", got, want)
	}
	c.Observations = []policy.Observation{
		{Check: "empty", Candidate: "c2", Actor: "runner", Outcome: "pass"},
		{Check: "review", Candidate: "c2", Actor: "editor", Outcome: "pass"},
	}
	want.Verdict, want.Reasons = "would_pass", []string{}
	if got := policy.Replay(c); !reflect.DeepEqual(got, want) {
		t.Fatalf("%+v want %+v", got, want)
	}
}
