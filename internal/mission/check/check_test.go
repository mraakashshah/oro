package check_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"oro/internal/mission/check"
	"oro/internal/mission/runner"
)

const raw = `{"version":1,"checks":[{"id":"empty","args":[],"stdin":"[]","base":{"exit":0,"stdout":"null","stderr":""},"want":{"exit":0,"stdout":"[]","stderr":""}}]}`

func TestCheckContract(t *testing.T) {
	if _, err := check.Parse([]byte(raw)); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{
		strings.Replace(raw, "null", "[]", 1), strings.Replace(raw, "empty", "", 1), strings.Replace(raw, `"exit":0`, `"exit":1,"exit":0`, 1),
		strings.Replace(raw, `"stderr":""`, `"ignored":""`, 1), strings.Replace(raw, `"args":[]`, `"args":null`, 1), `{"version":1,"checks":[]}`,
	} {
		if _, err := check.Parse([]byte(bad)); err == nil {
			t.Fatalf("accepted %s", bad)
		}
	}
}

type sandbox struct {
	value string
	err   error
}

func (s sandbox) Run(_ context.Context, _ runner.Artifact, _ []string, _ []byte) (runner.Result, error) {
	return runner.Result{Stdout: []byte(s.value)}, s.err
}

func TestCheckBehavior(t *testing.T) {
	suite, err := check.Parse([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		base   bool
		out    string
		failed int
	}{{true, "null", 0}, {false, "null", 1}, {true, "[]", 1}, {false, "[]", 0}, {false, "[]\n", 1}} {
		obs, err := suite.Observe(t.Context(), sandbox{value: tc.out}, runner.Artifact{}, tc.base)
		if err != nil || len(obs.Failures) != tc.failed || len(obs.Results) != 1 {
			t.Fatalf("%+v: %+v %v", tc, obs, err)
		}
	}
	if _, err := suite.Observe(t.Context(), sandbox{err: errors.New("offline")}, runner.Artifact{}, false); err == nil {
		t.Fatal("runner failure hidden")
	}
}
