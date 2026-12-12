package policy_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"oro/internal/mission/policy"
)

const wireCase = `{"version":1,"risk":"high","candidate":"c2","profiles":[` +
	`{"id":"editor","family":"a","roles":["implement","review"],"rank":9},` +
	`{"id":"peer","family":"a","roles":["review"],"rank":8},` +
	`{"id":"critic","family":"b","roles":["review"],"rank":7}],` +
	`"required":["empty","nonempty"],"observations":[` +
	`{"check":"empty","candidate":"c2","actor":"runner","outcome":"pass"},` +
	`{"check":"nonempty","candidate":"c2","actor":"runner","outcome":"pass"},` +
	`{"check":"review","candidate":"c2","actor":"critic","outcome":"pass"}]}`

func TestReplayWire(t *testing.T) {
	var c policy.Case
	if err := json.Unmarshal([]byte(wireCase), &c); err != nil {
		t.Fatal(err)
	}
	report := policy.Report{Version: 1, Simulation: true, Author: "editor", Reviewer: "critic", Verdict: "would_pass", Reasons: []string{}}
	blocked := policy.Report{Version: 1, Simulation: true, Verdict: "blocked", Reasons: []string{"no_implementer"}}
	for _, tc := range []struct {
		value any
		want  string
	}{
		{c, wireCase},
		{report, `{"version":1,"simulation":true,"author":"editor","reviewer":"critic","verdict":"would_pass","reasons":[]}`},
		{blocked, `{"version":1,"simulation":true,"author":"","reviewer":"","verdict":"blocked","reasons":["no_implementer"]}`},
	} {
		var b bytes.Buffer
		if err := json.NewEncoder(&b).Encode(tc.value); err != nil {
			t.Fatal(err)
		}
		if b.String() != tc.want+"\n" {
			t.Errorf("got %q, want %q", b.String(), tc.want+"\n")
		}
	}
}
