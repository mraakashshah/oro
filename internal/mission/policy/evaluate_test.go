package policy_test

import (
	"slices"
	"testing"

	"oro/internal/mission/policy"
)

func TestReplayEvidence(t *testing.T) {
	r := policy.Route{Author: "alice", Reviewer: "bob"}
	c := policy.Case{Candidate: "c", Required: []string{"ok", "bad", "unknown", "other", "old", "absent"}, Observations: []policy.Observation{
		{Check: "ok", Candidate: "c", Actor: "runner", Outcome: "pass"},
		{Check: "bad", Candidate: "c", Actor: "runner", Outcome: "fail"},
		{Check: "unknown", Candidate: "c", Actor: "runner", Outcome: "unknown"},
		{Check: "other", Candidate: "c", Actor: "alice", Outcome: "fail"},
		{Check: "old", Candidate: "b", Actor: "alice", Outcome: "fail"},
		{Check: "review", Candidate: "c", Actor: "alice", Outcome: "pass"},
	}}
	want := []string{"actor:other", "actor:review", "failed:bad", "missing:absent", "stale:old", "unknown:unknown"}
	if got := policy.Evaluate(c, r); !slices.Equal(want, got) {
		t.Fatalf("reasons %v, want %v", got, want)
	}
	c.Required = []string{"ok"}
	c.Observations = []policy.Observation{c.Observations[0], {Check: "review", Candidate: "c", Actor: "bob", Outcome: "pass"}}
	if got := policy.Evaluate(c, r); got == nil || len(got) != 0 {
		t.Fatalf("want empty array, got %#v", got)
	}
}
