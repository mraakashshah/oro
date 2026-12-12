// Package check compares pinned CLI behavior with owner-supplied observations.
package check

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"oro/internal/mission/runner"
	"oro/internal/mission/wire"
)

// Output specifies the exact process observation, including line endings.
type Output struct {
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout"`
	Stderr string `json:"stderr"`
}

// Probe pins the original behavior and the requested result separately.
type Probe struct {
	ID    string   `json:"id"`
	Args  []string `json:"args"`
	Stdin string   `json:"stdin"`
	Base  Output   `json:"base"`
	Want  Output   `json:"want"`
}

// Suite is frozen before either binary runs.
type Suite struct {
	Version int     `json:"version"`
	Checks  []Probe `json:"checks"`
}

// Parse requires a reproducible defect and unambiguous check identities.
func Parse(data []byte) (Suite, error) {
	if err := wire.Validate[Suite](data); err != nil {
		return Suite{}, err
	}
	var s Suite
	if err := json.Unmarshal(data, &s); err != nil {
		return Suite{}, fmt.Errorf("decode suite: %w", err)
	}
	if s.Version != 1 || len(s.Checks) == 0 || len(s.Checks) > 64 {
		return Suite{}, errors.New("expected version 1 with 1 to 64 checks")
	}
	ids := map[string]bool{}
	valid := regexp.MustCompile("^[a-z][a-z0-9_-]{0,31}$")
	changed := false
	for _, p := range s.Checks {
		if ids[p.ID] || !valid.MatchString(p.ID) {
			return Suite{}, errors.New("invalid or duplicate check ID")
		}
		ids[p.ID] = true
		if slices.ContainsFunc(p.Args, func(arg string) bool { return strings.ContainsRune(arg, 0) }) || min(p.Base.Exit, p.Want.Exit) < 0 || max(p.Base.Exit, p.Want.Exit) > 124 {
			return Suite{}, fmt.Errorf("invalid invocation or exit in %s", p.ID)
		}
		changed = changed || p.Base != p.Want
	}
	if !changed {
		return Suite{}, errors.New("no behavior change specified")
	}
	return s, nil
}

// Evidence retains hashes of actual streams without exposing private fixtures.
type Evidence struct {
	Commit   string            `json:"commit"`
	Tree     string            `json:"tree"`
	Artifact string            `json:"artifact"`
	Results  map[string]Result `json:"results"`
	Failures []string          `json:"failures"`
}

// Result records one external observation.
type Result struct {
	Exit   int    `json:"exit"`
	Stdout string `json:"stdout_sha256"`
	Stderr string `json:"stderr_sha256"`
}

type sandbox interface {
	Run(context.Context, runner.Artifact, []string, []byte) (runner.Result, error)
}

// Observe exposes only arguments and stdin to the program under test.
func (s Suite) Observe(ctx context.Context, d sandbox, art runner.Artifact, base bool) (Evidence, error) {
	e := Evidence{Commit: art.Commit, Tree: art.Tree, Artifact: art.SHA256, Results: map[string]Result{}, Failures: []string{}}
	for _, p := range s.Checks {
		got, err := d.Run(ctx, art, p.Args, []byte(p.Stdin))
		if err != nil {
			return e, fmt.Errorf("probe %s: %w", p.ID, err)
		}
		e.Results[p.ID] = Result{got.ExitCode, fmt.Sprintf("%x", sha256.Sum256(got.Stdout)), fmt.Sprintf("%x", sha256.Sum256(got.Stderr))}
		want := p.Want
		if base {
			want = p.Base
		}
		if (Output{got.ExitCode, string(got.Stdout), string(got.Stderr)}) != want {
			e.Failures = append(e.Failures, p.ID)
		}
	}
	return e, nil
}
