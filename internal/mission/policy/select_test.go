package policy_test

import (
	"slices"
	"testing"

	"oro/internal/mission/policy"
)

func TestReplaySelect(t *testing.T) {
	profiles := []policy.Profile{
		{ID: "editor", Family: "a", Roles: []string{"implement", "review"}, Rank: 9},
		{ID: "peer", Family: "a", Roles: []string{"review"}, Rank: 8},
		{ID: "critic", Family: "b", Roles: []string{"review"}, Rank: 7},
		{ID: "extra", Family: "c", Roles: []string{"review"}, Rank: 7},
	}
	if got := policy.Select(profiles[:1], "ordinary"); got != (policy.Route{Author: "editor", Reason: "no_reviewer"}) {
		t.Fatal(got)
	}
	for range 2 {
		for risk, want := range map[string]string{"ordinary": "peer", "high": "critic"} {
			if got := policy.Select(profiles, risk); got != (policy.Route{Author: "editor", Reviewer: want}) {
				t.Fatal(got)
			}
		}
		slices.Reverse(profiles)
	}
}
