package policy_test

import (
	"slices"
	"testing"

	"oro/internal/mission/policy"
)

func TestReplayAuthor(t *testing.T) {
	profiles := []policy.Profile{
		{ID: "beta", Family: "a", Roles: []string{"implement"}, Rank: 7},
		{ID: "alpha", Family: "z", Roles: []string{"implement"}, Rank: 7},
		{ID: "other", Family: "b", Roles: []string{"review"}, Rank: 9},
	}
	for range 2 {
		before := slices.Clone(profiles)
		if got := policy.Select(profiles, "ordinary"); got.Author != "alpha" || got.Reviewer != "other" || got.Reason != "" {
			t.Fatal(got)
		}
		for i, p := range profiles {
			if p.ID != before[i].ID {
				t.Fatal("selection reordered profiles")
			}
		}
		slices.Reverse(profiles)
	}
	if got := policy.Select(nil, "high"); got != (policy.Route{Reason: "no_implementer"}) {
		t.Fatal(got)
	}
}
