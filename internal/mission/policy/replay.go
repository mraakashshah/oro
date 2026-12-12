package policy

// Replay simulates a validated case. Its report cannot authorize a live effect.
func Replay(c Case) Report {
	r := Select(c.Profiles, c.Risk)
	report := Report{Version: 1, Simulation: true, Author: r.Author, Reviewer: r.Reviewer, Verdict: "blocked"}
	if r.Reason != "" {
		report.Reasons = []string{r.Reason}
		return report
	}
	report.Reasons = Evaluate(c, r)
	if len(report.Reasons) == 0 {
		report.Verdict = "would_pass"
	}
	return report
}
