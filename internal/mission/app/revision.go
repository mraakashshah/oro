package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// CandidateDir preserves the original layout for the first revision.
func (s Snapshot) CandidateDir(root string) string {
	name := "candidate"
	if s.Revision > 1 {
		name = fmt.Sprintf("candidate-r%d", s.Revision)
	}
	if s.FailedAttempt != nil {
		name += "-repair"
	}
	return filepath.Join(root, s.ID, name)
}

// Revise supersedes a stable proposal and rechecks the new baseline under
// the same effect lock used for execution and publication.
func (l Local) Revise(ctx context.Context, id string, revision int, digest string, p Plan) (Snapshot, error) {
	s, err := l.load(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	if digest == "" || s.Digest != digest || revision != s.Revision {
		return Snapshot{}, errors.New("revision or digest mismatch")
	}
	switch s.State {
	case "awaiting_decision", "approved", "refuted", "awaiting_review", "reviewed_local":
	default:
		return Snapshot{}, fmt.Errorf("cannot revise at %s", s.State)
	}
	if err := l.prepare(ctx, &p); err != nil {
		return Snapshot{}, err
	}
	comparison := s
	comparison.Plan = p
	next, err := comparison.approval()
	if err != nil {
		return Snapshot{}, err
	}
	if next == s.Digest {
		return Snapshot{}, errors.New("revision requires changed inputs or approach")
	}
	return l.locked(ctx, s, func() (Snapshot, error) {
		if _, err := os.Lstat(filepath.Join(l.Root, s.ID, "delivery")); !errors.Is(err, os.ErrNotExist) {
			return Snapshot{}, errors.New("publication state exists or is inaccessible")
		}
		successor := Snapshot{Version: s.Version, ID: s.ID, Revision: s.Revision + 1, Generation: s.Generation + 1, Parent: s.Digest, Repo: s.Repo, Seq: s.Seq, State: "reproducing", Plan: p, Failures: []string{}}
		saved, err := l.save(ctx, successor)
		if err != nil {
			return Snapshot{}, err
		}
		return l.advance(ctx, saved, "propose")
	})
}
