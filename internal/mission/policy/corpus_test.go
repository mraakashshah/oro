package policy_test

import (
	"encoding/json"
	"os"
	"testing"
)

func TestReplayCorpus(t *testing.T) {
	t.Parallel()

	const pass = `{"version":1,"simulation":true,"author":"editor","reviewer":"critic","verdict":"would_pass","reasons":[]}`
	const blocked = `{"version":1,"simulation":true,"author":"editor","reviewer":"critic","verdict":"blocked","reasons":`
	want := map[string]string{
		"valid":      pass,
		"ordinary":   `{"version":1,"simulation":true,"author":"editor","reviewer":"peer","verdict":"blocked","reasons":["actor:review"]}`,
		"tie":        pass,
		"no-author":  `{"version":1,"simulation":true,"author":"","reviewer":"","verdict":"blocked","reasons":["no_implementer"]}`,
		"no-critic":  `{"version":1,"simulation":true,"author":"editor","reviewer":"","verdict":"blocked","reasons":["no_reviewer"]}`,
		"moved":      blocked + `["stale:empty","stale:nonempty","stale:review"]}`,
		"forged":     blocked + `["actor:empty","actor:review"]}`,
		"incomplete": blocked + `["missing:review","unknown:nonempty"]}`,
		"defect":     blocked + `["failed:nonempty"]}`,
		"duplicate":  "",
		"malformed":  "",
		"empty":      "",
	}
	data, err := os.ReadFile("testdata/replay.json")
	if err != nil {
		t.Fatal(err)
	}
	var cases []struct {
		ID         string
		Input      json.RawMessage
		Exit       int
		Stdout     string
		Diagnostic string
	}
	if err := json.Unmarshal(data, &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases) != len(want) {
		t.Fatalf("got %d cases, want %d", len(cases), len(want))
	}
	inputs := make(map[string]string)
	for _, c := range cases {
		report, ok := want[c.ID]
		if !ok {
			t.Fatalf("unknown or repeated case %q", c.ID)
		}
		delete(want, c.ID)
		if len(c.Input) == 0 || c.Input[0] != '{' {
			t.Fatalf("%s: missing input object", c.ID)
		}
		if prev, exists := inputs[string(c.Input)]; exists {
			t.Fatalf("%s repeats %s input", c.ID, prev)
		}
		inputs[string(c.Input)] = c.ID
		if report == "" {
			if c.Exit != 1 || c.Stdout != "" || c.Diagnostic != "invalid_case" {
				t.Errorf("%s: expected invalid_case with exit 1 and no stdout", c.ID)
			}
		} else if c.Exit != 0 || c.Stdout != report+"\n" || c.Diagnostic != "" {
			t.Errorf("%s: expected exit 0 and only %s followed by LF", c.ID, report)
		}
	}
}
