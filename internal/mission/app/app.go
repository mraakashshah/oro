// Package app coordinates local evidence collection for owner-supplied candidates.
package app

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"oro/internal/mission/check"
	"oro/internal/mission/policy"
	"oro/internal/mission/runner"
	"oro/internal/mission/store"
)

// Plan pins both inputs and the environment before requesting approval.
type Plan struct {
	Repair    bool             `json:"repair,omitempty"`
	Files     []string         `json:"files,omitempty"`
	Risk      string           `json:"risk,omitempty"`
	Cohort    *policy.Cohort   `json:"cohort,omitempty"`
	Decision  *policy.Decision `json:"selection,omitempty"`
	Route     *policy.Route    `json:"route,omitempty"`
	Objective string           `json:"objective"`
	Base      string           `json:"base"`
	Candidate string           `json:"candidate"`
	Image     string           `json:"image"`
	Context   string           `json:"context"`
	Suite     check.Suite      `json:"suite"`
}

// Snapshot includes the original proposal and the latest independent results.
type Snapshot struct {
	FailedAttempt *FailedAttempt  `json:"failed_attempt,omitempty"`
	Parent        string          `json:"parent_digest,omitempty"`
	Prior         string          `json:"prior,omitempty"`
	Generation    int64           `json:"generation,omitempty"`
	Generated     *Generated      `json:"generated,omitempty"`
	Version       int             `json:"version"`
	ID            string          `json:"id"`
	Seq           int64           `json:"seq"`
	Revision      int             `json:"revision"`
	State         string          `json:"state"`
	Repo          string          `json:"repository"`
	Digest        string          `json:"digest"`
	Plan          Plan            `json:"plan"`
	Before        check.Evidence  `json:"baseline"`
	After         *check.Evidence `json:"candidate_evidence,omitempty"`
	Failures      []string        `json:"failures"`
	Blocker       string          `json:"blocker,omitempty"`
}

type executor interface {
	Build(context.Context, string, string) (runner.Artifact, error)
	Test(context.Context, string, string) error
	Run(context.Context, runner.Artifact, []string, []byte) (runner.Result, error)
}

// Local binds the journal and execution to a single checkout.
type Local struct {
	Root, Repo string
	Executor   executor
}

func (s Snapshot) approval() (string, error) {
	subject := []any{"local-check-v1", s.ID, s.Revision, s.Repo, s.Plan, s.Before}
	if s.Revision > 1 {
		if s.Parent == "" {
			return "", errors.New("missing parent digest")
		}
		subject = append(subject, s.Parent)
	}
	b, err := json.Marshal(subject)
	if err != nil {
		return "", fmt.Errorf("encode approval: %w", err)
	}
	return fmt.Sprintf("%x", sha256.Sum256(b)), nil
}

func (l Local) save(ctx context.Context, s Snapshot) (Snapshot, error) {
	seq := s.Seq
	s.Seq++
	b, err := json.Marshal(s)
	if err != nil {
		return Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	if seq == 0 {
		err = store.Create(ctx, l.Root, s.ID, b)
	} else {
		err = store.Commit(ctx, l.Root, s.ID, seq, b)
	}
	if err != nil {
		return Snapshot{}, fmt.Errorf("record %s (%s): %w", s.ID, s.State, err)
	}
	return s, nil
}

func (l Local) prepare(ctx context.Context, p *Plan) error {
	if p.Repair && p.Route == nil {
		return errors.New("repair requires model generation")
	}
	if len(p.Objective) > 8192 {
		return errors.New("objective exceeds 8192 bytes")
	}
	if strings.TrimSpace(p.Objective) == "" || (p.Candidate == "") == (p.Route == nil) || p.Base == p.Candidate || len(p.Suite.Checks) == 0 {
		return errors.New("supply an objective, distinct commits and checks")
	}
	return l.route(ctx, p)
}

// Propose reproduces the reported behavior before the candidate can run.
func (l Local) Propose(ctx context.Context, p Plan) (Snapshot, error) {
	if err := l.prepare(ctx, &p); err != nil {
		return Snapshot{}, err
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Snapshot{}, fmt.Errorf("mission identity: %w", err)
	}
	s := Snapshot{Version: 1, ID: fmt.Sprintf("%x", id), Revision: 1, State: "reproducing", Repo: l.Repo, Plan: p, Failures: []string{}}
	saved, err := l.save(ctx, s)
	if err != nil {
		return Snapshot{}, err
	}
	return l.start(ctx, saved, "propose")
}

func (l Local) observe(ctx context.Context, s Snapshot, base bool) (Snapshot, error) {
	d := fenced{l.sandbox(s), l, s.ID, s.Seq}
	repo, oid := l.Repo, s.Plan.Candidate
	if s.Generated != nil {
		repo, oid = s.Generated.Directory, s.Generated.Commit
	}
	if base {
		oid = s.Plan.Base
	}
	stage := "sandbox build"
	art, err := d.Build(ctx, repo, oid)
	if err == nil && !base {
		stage = "repository tests"
		err = d.Test(ctx, repo, oid)
	}
	var e check.Evidence
	if err == nil {
		stage = "behavior checks"
		e, err = s.Plan.Suite.Observe(ctx, d, art, base)
	}
	if e.Results != nil {
		s.Failures = e.Failures
		if base {
			s.Before = e
		} else {
			s.After = &e
		}
	}
	if err != nil {
		s.State = "blocked"
		s.Blocker = stage + " incomplete"
		if len(e.Failures) > 0 {
			s.State = "refuted"
		}
		return l.save(context.WithoutCancel(ctx), s)
	}
	if base {
		s.State = "awaiting_decision"
		s.Digest, err = s.approval()
		if err != nil {
			return Snapshot{}, err
		}
	} else {
		s.State = "awaiting_review"
	}
	if len(e.Failures) > 0 {
		return l.refuted(ctx, s)
	}
	if s.State == "awaiting_review" && s.Generated != nil {
		return l.review(ctx, s)
	}
	return l.save(context.WithoutCancel(ctx), s)
}

func (l Local) load(ctx context.Context, id string) (Snapshot, error) {
	seq, b, err := store.Load(ctx, l.Root, id)
	if err != nil {
		return Snapshot{}, fmt.Errorf("load mission: %w", err)
	}
	var s Snapshot
	if err := json.Unmarshal(b, &s); err != nil {
		return Snapshot{}, fmt.Errorf("snapshot: %w", err)
	}
	if s.Version != 1 || s.ID != id || s.Seq != seq || s.Repo != l.Repo {
		return Snapshot{}, errors.New("mission identity mismatch")
	}
	if s.Digest != "" {
		want, err := s.approval()
		if err != nil || s.Digest != want {
			return Snapshot{}, errors.New("proposal changed")
		}
	}
	return s, nil
}

func (s Snapshot) canObserve(action string) bool {
	switch action {
	case "run":
		return s.State == "approved"
	case "resume":
		return s.State == "paused" || s.State == "blocked" || s.State == "reproducing" || s.State == "validating" || s.State == "implementing" || s.State == "reviewing"
	case "verify":
		return s.State == "awaiting_review"
	default:
		return false
	}
}

// Apply performs one checked transition against the last committed sequence.
func (l Local) Apply(ctx context.Context, id, action string, revision int, digest string) (Snapshot, error) {
	s, err := l.load(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	if action == "status" || action == "inspect" {
		return s, nil
	}
	if action == "cancel" || action == "pause" {
		return l.control(ctx, s, action)
	}
	switch {
	case action == "approve" && s.State == "awaiting_decision" && revision == s.Revision && digest != "" && digest == s.Digest:
		s.State = "approved"
		return l.save(ctx, s)
	case s.canObserve(action):
		return l.start(ctx, s, action)
	default:
		return Snapshot{}, fmt.Errorf("refused %s at %s: check state, revision and digest", action, s.State)
	}
}
