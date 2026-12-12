package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"

	"oro/internal/mission/check"
	"oro/internal/mission/policy"
	"oro/internal/mission/store"
	"oro/internal/mission/wire"
)

type shadowCase struct {
	Family    string        `json:"family"`
	Objective string        `json:"objective"`
	Base      string        `json:"base"`
	Files     []string      `json:"files"`
	Checks    []check.Probe `json:"checks"`
}
type manifest struct {
	Context string       `json:"context"`
	Image   string       `json:"image"`
	Cases   []shadowCase `json:"cases"`
}

// ShadowReport withholds a consumable cohort until every pair is complete.
type ShadowReport struct {
	Digest   string         `json:"digest"`
	Registry string         `json:"registry"`
	Domain   string         `json:"domain"`
	Families []string       `json:"families"`
	Runs     []shadowRun    `json:"runs,omitempty"`
	Cohort   *policy.Cohort `json:"cohort,omitempty"`
}
type shadowRun struct {
	ReviewFinding string       `json:"review_finding,omitempty"`
	Family        string       `json:"family"`
	ID            string       `json:"mission"`
	Route         policy.Route `json:"route"`
	State         string       `json:"state"`
}

var familyID = regexp.MustCompile("^[a-z0-9_-]{1,64}$")

func (c shadowCase) valid() bool {
	return familyID.MatchString(c.Family) && strings.TrimSpace(c.Objective) != "" && len(c.Objective) <= 8192 && len(c.Files) > 0
}

func (l Local) freeze(ctx context.Context, data []byte, r *ShadowReport) ([]Plan, error) {
	if err := wire.Validate[manifest](data); err != nil {
		return nil, fmt.Errorf("shadow manifest: %w", err)
	}
	var m manifest
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("decode manifest: %w", err)
	}
	if len(m.Cases) == 0 || m.Context == "" || !regexp.MustCompile("^sha256:[a-f0-9]{64}$").MatchString(m.Image) {
		return nil, errors.New("expected pinned sandbox and evaluation cases")
	}
	seen := map[string]bool{}
	var plans []Plan
	for _, issue := range m.Cases {
		if seen[issue.Family] || !issue.valid() {
			return nil, errors.New("distinct family, objective and source scope required")
		}
		seen[issue.Family] = true
		raw, err := json.Marshal(check.Suite{Version: 1, Checks: issue.Checks})
		if err != nil {
			return nil, fmt.Errorf("encode checks: %w", err)
		}
		suite, err := check.Parse(raw)
		if err != nil {
			return nil, fmt.Errorf("shadow checks: %w", err)
		}
		p := Plan{Base: issue.Base, Files: issue.Files, Objective: issue.Objective, Context: m.Context, Image: m.Image, Suite: suite, Route: &policy.Route{}}
		if err := l.route(ctx, &p); err != nil {
			return nil, err
		}
		if r.Domain != "" && r.Domain != p.Decision.Domain {
			return nil, errors.New("mixed task domains")
		}
		r.Domain = p.Decision.Domain
		r.Families = append(r.Families, issue.Family)
		plans = append(plans, p)
	}
	r.Registry = policy.Registry
	r.Digest = fmt.Sprintf("%x", sha256.Sum256([]byte("shadow-v1\x00"+l.Repo+"\x00"+policy.Registry+"\x00"+string(data))))
	return plans, nil
}

// Shadow previews a paired experiment or runs the exact approved bytes once.
// Nonproduction journals cannot be opened by normal mission publication.
func (l Local) Shadow(ctx context.Context, data []byte, digest string) (ShadowReport, error) {
	var r ShadowReport
	plans, err := l.freeze(ctx, data, &r)
	if err != nil || digest == "" {
		return r, err
	}
	if digest != r.Digest {
		return r, errors.New("shadow approval mismatch")
	}
	root := filepath.Join(l.Root, "shadow")
	if err := store.Create(ctx, root, digest[:32], data); err != nil {
		return r, fmt.Errorf("reserve shadow evaluation: %w", err)
	}
	l.Root = filepath.Join(root, digest[:32], "runs")
	c := policy.Cohort{Version: policy.Registry, Domain: r.Domain, Harness: "go-cli-v1", Risk: "ordinary"}
	for i, p := range plans {
		pair, err := l.compare(ctx, p, r.Families[i], &r)
		if err != nil {
			return r, err
		}
		c.Pairs = append(c.Pairs, pair)
	}
	r.Cohort = &c
	raw, err := json.Marshal(r)
	if err != nil {
		return ShadowReport{}, fmt.Errorf("encode cohort: %w", err)
	}
	if err := store.Commit(ctx, root, digest[:32], 1, raw); err != nil {
		return ShadowReport{}, fmt.Errorf("record cohort: %w", err)
	}
	return r, nil
}

func (l Local) compare(ctx context.Context, p Plan, family string, r *ShadowReport) (policy.Pair, error) {
	pair := policy.Pair{Family: family}
	var coin [1]byte
	if _, err := rand.Read(coin[:]); err != nil {
		return pair, fmt.Errorf("assignment order: %w", err)
	}
	route := OrdinaryRoute()
	if coin[0]%2 == 1 {
		route.Author, route.Reviewer = route.Reviewer, route.Author
	}
	var before check.Evidence
	sessions := map[string]bool{}
	var incomplete []error
	for i := range 2 {
		s, err := l.shadowAttempt(ctx, p, route)
		if err != nil {
			return pair, err
		}
		run := shadowRun{Family: family, ID: s.ID, Route: route, State: s.State}
		if s.Generated != nil {
			run.ReviewFinding = s.Generated.ReviewFinding
		}
		r.Runs = append(r.Runs, run)
		if i > 0 && !reflect.DeepEqual(before, s.Before) {
			return pair, errors.New("baseline drift")
		}
		before = s.Before
		outcome, err := score(s, route, sessions)
		if err != nil {
			incomplete = append(incomplete, fmt.Errorf("shadow %s: %w", s.ID, err))
		}
		if route.Author == policy.Sonnet {
			pair.Sonnet = outcome
		} else {
			pair.Opus = outcome
		}
		route.Author, route.Reviewer = route.Reviewer, route.Author
	}
	return pair, errors.Join(incomplete...)
}

func (l Local) shadowAttempt(ctx context.Context, p Plan, route policy.Route) (Snapshot, error) {
	s, err := l.Propose(ctx, p)
	if err != nil {
		return s, err
	}
	if s.State != "awaiting_decision" {
		return s, fmt.Errorf("baseline %s: %s", s.ID, s.State)
	}
	// Bind the randomized assignment before any approval or model access.
	s.Plan.Route = &route
	s.Plan.Decision.Route = route
	s.Plan.Decision.Basis = "shadow"
	s.Parent = s.Digest
	s.Generation++
	s.Revision++
	s.Digest, err = s.approval()
	if err != nil {
		return s, err
	}
	s, err = l.save(ctx, s)
	if err != nil {
		return s, err
	}
	s, err = l.Apply(ctx, s.ID, "approve", s.Revision, s.Digest)
	if err != nil {
		return s, err
	}
	return l.Apply(ctx, s.ID, "run", 0, "")
}

func score(s Snapshot, route policy.Route, sessions map[string]bool) (string, error) {
	a := s.Generated
	if a == nil || a.Author != route.Author || a.Session == "" || sessions[a.Session] || s.After == nil || s.After.Commit != a.Commit || s.Blocker != "" {
		return "", fmt.Errorf("incomplete observation %s %s", s.State, s.Blocker)
	}
	sessions[a.Session] = true
	if s.State == "refuted" && len(s.After.Failures) > 0 {
		return "fail", nil
	}
	if a.Reviewer != route.Reviewer || a.ReviewSession == "" || sessions[a.ReviewSession] {
		return "", errors.New("unconfirmed review")
	}
	sessions[a.ReviewSession] = true
	switch s.State {
	case "reviewed_local":
		return "pass", nil
	case "refuted":
		return "fail", nil
	default:
		return "", errors.New("no conclusive verdict")
	}
}
