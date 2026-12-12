// Package policy evaluates synthetic mission replay cases.
package policy

// Case describes the complete input to one offline simulation.
type Case struct {
	Version      int           `json:"version"`
	Risk         string        `json:"risk"`
	Candidate    string        `json:"candidate"`
	Profiles     []Profile     `json:"profiles"`
	Required     []string      `json:"required"`
	Observations []Observation `json:"observations"`
}

// Profile represents a distinct qualified model in the fixture.
type Profile struct {
	ID     string   `json:"id"`
	Family string   `json:"family"`
	Roles  []string `json:"roles"`
	Rank   int      `json:"rank"`
}

// Observation records the supplied actor and outcome for one check.
type Observation struct {
	Check     string `json:"check"`
	Candidate string `json:"candidate"`
	Actor     string `json:"actor"`
	Outcome   string `json:"outcome"`
}

// Route names the selected model identities or the reason selection failed.
type Route struct {
	Author   string `json:"author"`
	Reviewer string `json:"reviewer"`
	Reason   string `json:"reason"`
}

// Report is the simulation verdict emitted by mission replay.
type Report struct {
	Version    int      `json:"version"`
	Simulation bool     `json:"simulation"`
	Author     string   `json:"author"`
	Reviewer   string   `json:"reviewer"`
	Verdict    string   `json:"verdict"`
	Reasons    []string `json:"reasons"`
}
