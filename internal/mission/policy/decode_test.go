package policy_test

import (
	"strings"
	"testing"

	"oro/internal/mission/policy"
)

func TestReplayDecode(t *testing.T) {
	const minimal = `{"version":1,"risk":"ordinary","candidate":"c","profiles":[],"required":["x"],"observations":[]}`
	const boundary = 65536
	for _, valid := range []string{
		minimal,
		wireCase + strings.Repeat(" ", boundary-len(wireCase)),
		strings.Replace(wireCase, `"rank":9`, `"rank":0`, 1),
		strings.Replace(wireCase, `"rank":9`, `"rank":100`, 1),
		strings.Replace(wireCase, `"editor"`, `"a_12345678901234567890123456789-"`, 1),
		strings.Replace(wireCase, `"candidate":"c2","actor":"runner","outcome":"pass"`, `"candidate":"stale","actor":"wrong","outcome":"fail"`, 1),
		strings.Replace(wireCase, `"pass"`, `"unknown"`, 1),
	} {
		if _, err := policy.Decode([]byte(valid)); err != nil {
			t.Errorf("valid case: %v", err)
		}
	}
	if _, err := policy.Decode([]byte(wireCase + strings.Repeat(" ", boundary+1-len(wireCase)))); err == nil {
		t.Error("accepted 65537 bytes")
	}
	for _, tc := range []struct{ find, replacement string }{
		{`"version":1`, `"version":2`},
		{`"version":1`, `"version":1.0`},
		{`"high"`, `"low"`},
		{`"c2"`, `"-bad"`},
		{`"editor"`, `"runner"`},
		{`"editor"`, `"peer"`},
		{`"editor"`, `"a_12345678901234567890123456789-0"`},
		{`"editor"`, `"Editor"`},
		{`"family":"a"`, `"family":"2"`},
		{`"rank":9`, `"rank":1e1`},
		{`"rank":9`, `"rank":-1`},
		{`"rank":9`, `"rank":101`},
		{`["review"]`, `[]`},
		{`["review"]`, `["review","review"]`},
		{`["review"]`, `["other"]`},
		{`["empty","nonempty"]`, `[]`},
		{`["empty","nonempty"]`, `["empty","nonempty","empty"]`},
		{`["empty","nonempty"]`, `["empty","nonempty","review"]`},
		{`["empty","nonempty"]`, `["empty","nonempty","!"]`},
		{`"check":"empty"`, `"check":"nonempty"`},
		{`"check":"empty"`, `"check":"undefined"`},
		{`"check":"empty","candidate":"c2"`, `"check":"empty","candidate":"!"`},
		{`"runner"`, `"run ner"`},
		{`"pass"`, `"PASS"`},
	} {
		raw := strings.Replace(wireCase, tc.find, tc.replacement, 1)
		if _, err := policy.Decode([]byte(raw)); err == nil {
			t.Errorf("accepted %s -> %s", tc.find, tc.replacement)
		}
	}
}
