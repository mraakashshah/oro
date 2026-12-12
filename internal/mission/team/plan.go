// Package team plans disjoint work and evaluates the combined product.
package team

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"

	"oro/internal/mission/check"
	"oro/internal/mission/policy"
	"oro/internal/mission/wire"
)

// Spec is the owner's private description of a product change.
type Spec struct {
	Version   int           `json:"version"`
	Objective string        `json:"objective"`
	Base      string        `json:"base"`
	Context   string        `json:"context"`
	Image     string        `json:"image"`
	Tasks     []Task        `json:"tasks"`
	Joint     []check.Probe `json:"joint"`
	Decisions []Decision    `json:"decisions"`
}

// Task assigns exclusive ownership of existing source files.
type Task struct {
	ID        string        `json:"id"`
	Objective string        `json:"objective"`
	Needs     []string      `json:"needs"`
	Files     []string      `json:"files"`
	Candidate string        `json:"candidate"`
	Checks    []check.Probe `json:"checks"`
}

// Decision binds one owner choice to a concrete integration probe.
type Decision struct {
	Question string   `json:"question"`
	Options  []Option `json:"options"`
	Answer   string   `json:"answer"`
}

// Option pairs a public requirement with its private verification.
type Option struct {
	ID    string      `json:"id"`
	Claim string      `json:"claim"`
	Probe check.Probe `json:"probe"`
}

// Proposal omits test inputs and expected outputs.
type Proposal struct {
	Routes              map[string]policy.Decision `json:"routes,omitempty"`
	IntegrationReviewer string                     `json:"integration_reviewer,omitempty"`
	State               string                     `json:"state"`
	Digest              string                     `json:"digest,omitempty"`
	Questions           []string                   `json:"questions,omitempty"`
	Claims              []string                   `json:"claims,omitempty"`
	Waves               [][]string                 `json:"waves,omitempty"`
	Checks              []string                   `json:"checks,omitempty"`
	spec                Spec
	suite               check.Suite
	tasks               map[string]Task
}

var (
	idPattern   = regexp.MustCompile("^[a-z][a-z0-9_-]{0,31}$")
	oidPattern  = regexp.MustCompile("^[a-f0-9]{40}([a-f0-9]{24})?$")
	filePattern = regexp.MustCompile(`^([A-Za-z0-9_-]+/)*[A-Za-z0-9_]+\.go$`)
)

func (s Spec) valid() bool {
	return s.Version == 1 && strings.TrimSpace(s.Objective) != "" && oidPattern.MatchString(s.Base) && s.Context != "" && s.Image != "" && len(s.Tasks) >= 2 && len(s.Tasks) <= 16
}

// Plan freezes the exact owner input, including all private expectations.
func Plan(repo string, data []byte) (Proposal, error) {
	var p Proposal
	if err := wire.Validate[Spec](data); err != nil {
		return p, fmt.Errorf("team specification: %w", err)
	}
	if err := json.Unmarshal(data, &p.spec); err != nil {
		return p, fmt.Errorf("decode team: %w", err)
	}
	s := p.spec
	if !s.valid() {
		return p, errors.New("expected a version 1 objective, pinned base, sandbox and 2 to 16 tasks")
	}
	if err := p.schedule(); err != nil {
		return p, err
	}
	joint := s.Joint
	for _, d := range s.Decisions {
		option, err := d.resolve()
		if err != nil {
			return p, err
		}
		if d.Answer == "" {
			p.Questions = append(p.Questions, d.Question)
			continue
		}
		p.Claims = append(p.Claims, option.Claim)
		joint = append(joint, option.Probe)
	}
	if len(p.Questions) > 0 {
		p.State = "awaiting_decision"
		return p, nil
	}
	if err := p.acceptance(joint); err != nil {
		return p, err
	}
	if err := p.roles(); err != nil {
		return p, err
	}
	routes, err := json.Marshal(p.Routes)
	if err != nil {
		return p, fmt.Errorf("encode team policy: %w", err)
	}
	p.State = "awaiting_approval"
	p.Digest = fmt.Sprintf("%x", sha256.Sum256([]byte("team-v2\x00"+string(routes)+"\x00"+repo+"\x00"+string(data))))
	return p, nil
}

func (d Decision) resolve() (Option, error) {
	var selected Option
	if strings.TrimSpace(d.Question) == "" || len(d.Options) < 2 {
		return selected, errors.New("a decision needs a question and alternatives")
	}
	seen := map[string]bool{}
	for _, o := range d.Options {
		if !idPattern.MatchString(o.ID) || seen[o.ID] || strings.TrimSpace(o.Claim) == "" {
			return selected, errors.New("invalid decision alternative")
		}
		seen[o.ID] = true
		if o.ID == d.Answer {
			selected = o
		}
	}
	if d.Answer != "" && selected.ID == "" {
		return selected, fmt.Errorf("unknown decision answer %q", d.Answer)
	}
	return selected, nil
}

func (p *Proposal) schedule() error {
	p.tasks = map[string]Task{}
	owners := map[string]string{}
	for _, t := range p.spec.Tasks {
		if !idPattern.MatchString(t.ID) || p.tasks[t.ID].ID != "" || strings.TrimSpace(t.Objective) == "" || len(t.Files) == 0 {
			return errors.New("invalid task identity, objective or scope")
		}
		if t.Candidate != "" && (!oidPattern.MatchString(t.Candidate) || t.Candidate == p.spec.Base) {
			return fmt.Errorf("invalid candidate for %s", t.ID)
		}
		for _, name := range t.Files {
			if !filePattern.MatchString(name) || strings.HasSuffix(name, "_test.go") || owners[name] != "" {
				return fmt.Errorf("invalid or conflicting write scope %q", name)
			}
			owners[name] = t.ID
		}
		p.tasks[t.ID] = t
	}
	return p.order()
}

func (p *Proposal) order() error {
	done := map[string]bool{}
	for len(done) < len(p.tasks) {
		var wave []string
		for id, t := range p.tasks {
			if !done[id] && !slices.ContainsFunc(t.Needs, func(dep string) bool { return !done[dep] }) {
				wave = append(wave, id)
			}
		}
		if len(wave) == 0 {
			return errors.New("cyclic or unknown dependency")
		}
		slices.Sort(wave)
		p.Waves = append(p.Waves, wave)
		for _, id := range wave {
			done[id] = true
		}
	}
	return nil
}

func suite(probes []check.Probe) (check.Suite, error) {
	data, err := json.Marshal(check.Suite{Version: 1, Checks: probes})
	if err != nil {
		return check.Suite{}, fmt.Errorf("encode checks: %w", err)
	}
	parsed, err := check.Parse(data)
	if err != nil {
		return check.Suite{}, fmt.Errorf("parse checks: %w", err)
	}
	return parsed, nil
}

func (p *Proposal) acceptance(joint []check.Probe) error {
	if len(joint) == 0 {
		return errors.New("at least one cross-task check is required")
	}
	var probes []check.Probe
	for _, t := range p.spec.Tasks {
		if _, err := suite(t.Checks); err != nil {
			return fmt.Errorf("task %s: %w", t.ID, err)
		}
		probes = append(probes, t.Checks...)
	}
	for _, j := range joint {
		if slices.ContainsFunc(probes, func(c check.Probe) bool { return j.Stdin == c.Stdin && slices.Equal(j.Args, c.Args) }) {
			return errors.New("joint invocation duplicates a child check")
		}
	}
	all, err := suite(append(probes, joint...))
	if err != nil {
		return fmt.Errorf("integrated checks: %w", err)
	}
	p.suite = all
	for _, c := range all.Checks {
		p.Checks = append(p.Checks, c.ID)
	}
	return nil
}
