package policy_test

import (
	"fmt"
	"testing"

	"oro/internal/mission/policy"
)

func TestPairedSelection(t *testing.T) {
	c := policy.Cohort{Version: policy.Registry, Domain: "single", Harness: "go-cli-v1", Risk: "ordinary"}
	for i := range 30 {
		c.Pairs = append(c.Pairs, policy.Pair{Family: fmt.Sprint(i), Sonnet: "fail", Opus: "pass"})
	}
	d, err := policy.Choose("single", "ordinary", &c)
	if err != nil || d.Route.Author != policy.Opus || d.Route.Reviewer != policy.Sonnet || d.Opus != 886483 || d.Basis != "paired" {
		t.Fatalf("%+v %v", d, err)
	}
	c.Pairs[0].Family = "1"
	if _, err = policy.Choose("single", "ordinary", &c); err == nil {
		t.Fatal("duplicate family")
	}
	c.Pairs = c.Pairs[1:]
	d, err = policy.Choose("single", "ordinary", &c)
	if err != nil || d.Basis != "cold_start" || d.Route.Author != policy.Sonnet {
		t.Fatal(d, err)
	}
	c.Pairs[0].Opus = "critical"
	if _, err = policy.Choose("single", "ordinary", &c); err == nil {
		t.Fatal("critical escape")
	}
	c.Version = "stale"
	if _, err = policy.Choose("single", "ordinary", &c); err == nil {
		t.Fatal("old registry")
	}
	if _, err = policy.Choose("single", "high", nil); err == nil {
		t.Fatal("same family")
	}
	d, err = policy.Choose("multi", "ordinary", nil)
	if err != nil || d.Route.Author != policy.Opus {
		t.Fatal(d, err)
	}
}

func TestPairedTieBreak(t *testing.T) {
	for domain, want := range map[string]string{"single": policy.Sonnet, "multi": policy.Opus} {
		c := policy.Cohort{Version: policy.Registry, Domain: domain, Harness: "go-cli-v1", Risk: "ordinary"}
		for i := range 30 {
			c.Pairs = append(c.Pairs, policy.Pair{Family: fmt.Sprint(i), Sonnet: "pass", Opus: "pass"})
		}
		d, err := policy.Choose(domain, "ordinary", &c)
		if err != nil || d.Basis != "paired" || d.Route.Author != want || d.Sonnet != d.Opus {
			t.Fatal(d, err)
		}
	}
}
