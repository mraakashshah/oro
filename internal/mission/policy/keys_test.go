package policy_test

import (
	"strings"
	"testing"

	"oro/internal/mission/policy"
)

func TestReplayKeys(t *testing.T) {
	for _, valid := range []string{
		wireCase,
		strings.Replace(wireCase, `"version":1,"risk":"high"`, `"risk":"high","version":1`, 1),
		strings.Replace(wireCase, `"id"`, `"i\u0064"`, 1) + "\n\t",
	} {
		if _, err := policy.Decode([]byte(valid)); err != nil {
			t.Fatalf("rejected valid case: %v", err)
		}
	}
	for _, tc := range []struct{ name, find, replace string }{
		{"duplicate root", `"version":1`, `"version":1,"version":1`},
		{"duplicate nested", `"rank":9`, `"rank":9,"rank":0`},
		{"duplicate escaped", `"actor":"critic"`, `"act\u006fr":"peer","actor":"critic"`},
		{"unknown", `"family":"a"`, `"family":"a","extra":true`},
		{"case mismatch", `"outcome"`, `"Outcome"`},
		{"missing", `,"rank":9`, ""},
		{"missing list", `"profiles":`, `"other":`},
		{"null number", `"rank":9`, `"rank":null`},
		{"null item", `"empty"`, `null`},
		{"null outcome", `"pass"`, `null`},
		{"object for list", `["review"]`, `{}`},
		{"wrong element", `"runner"`, `32`},
		{"wrong scalar", `"rank":9`, `"rank":"9"`},
		{"invalid encoding", `"editor"`, "\"ed\xffitor\""},
		{"broken object", `"editor"`, `"editor`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			raw := strings.Replace(wireCase, tc.find, tc.replace, 1)
			if _, err := policy.Decode([]byte(raw)); err == nil {
				t.Fatal("accepted invalid case")
			}
		})
	}
	for _, invalid := range []string{"", "null", "[]", "{}", wireCase + "{}", wireCase + "!", wireCase[:len(wireCase)-1]} {
		if _, err := policy.Decode([]byte(invalid)); err == nil {
			t.Errorf("accepted %q", invalid)
		}
	}
}
