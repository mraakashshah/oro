package policy

import "slices"

func reason(o Observation, candidate, actor string) string {
	switch {
	case o.Check == "":
		return "missing"
	case o.Candidate != candidate:
		return "stale"
	case o.Actor != actor:
		return "actor"
	case o.Outcome == "fail":
		return "failed"
	case o.Outcome != "pass":
		return "unknown"
	default:
		return ""
	}
}

// Evaluate checks the selected reviewer and every required observation against one candidate.
func Evaluate(c Case, r Route) []string {
	observations := make(map[string]Observation, len(c.Observations))
	for _, o := range c.Observations {
		observations[o.Check] = o
	}
	reasons := []string{}
	check := func(id, actor string) {
		if why := reason(observations[id], c.Candidate, actor); why != "" {
			reasons = append(reasons, why+":"+id)
		}
	}
	for _, id := range c.Required {
		check(id, "runner")
	}
	check("review", r.Reviewer)
	slices.Sort(reasons)
	return reasons
}
