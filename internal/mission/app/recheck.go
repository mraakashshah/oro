package app

import (
	"context"
	"errors"
	"fmt"
	"reflect"

	"oro/internal/mission/check"
)

// Recheck verifies an immutable review subject without calling either model.
// It leaves historical observations intact even when the runner has drifted.
func (l Local) Recheck(ctx context.Context, id string) (Snapshot, error) {
	s, err := l.load(ctx, id)
	if err != nil {
		return Snapshot{}, err
	}
	g := s.Generated
	if s.State != "reviewed_local" || g == nil || s.After == nil || s.After.Commit != g.Commit || g.Directory != s.CandidateDir(l.Root) || s.Before.Commit != s.Plan.Base || s.Digest == "" {
		return Snapshot{}, errors.New("expected a reviewed generated commit")
	}
	if !s.reviewMatches() {
		return Snapshot{}, errors.New("independent review mismatch")
	}
	return l.locked(ctx, s, func() (Snapshot, error) {
		d := l.sandbox(s)
		if err := reconcile(ctx, d, s.ID); err != nil {
			return Snapshot{}, err
		}
		f := fenced{d, l, id, s.Seq}
		if err := s.reproduce(ctx, f, l.Repo, s.Before, true); err != nil {
			return Snapshot{}, err
		}
		if err := s.reproduce(ctx, f, g.Directory, *s.After, false); err != nil {
			return Snapshot{}, err
		}
		if err := f.current(ctx); err != nil {
			return Snapshot{}, err
		}
		return s, nil
	})
}

func (s Snapshot) reproduce(ctx context.Context, d fenced, repo string, want check.Evidence, base bool) error {
	art, err := d.Build(ctx, repo, want.Commit)
	if err != nil {
		return fmt.Errorf("rebuild %s: %w", want.Commit, err)
	}
	if !base {
		if err := d.Test(ctx, repo, want.Commit); err != nil {
			return fmt.Errorf("retest %s: %w", want.Commit, err)
		}
	}
	got, err := s.Plan.Suite.Observe(ctx, d, art, base)
	if err != nil {
		return fmt.Errorf("repeat probes: %w", err)
	}
	if len(got.Failures) > 0 || !reflect.DeepEqual(got, want) {
		return fmt.Errorf("evidence drift for %s", want.Commit)
	}
	return nil
}

func (s Snapshot) reviewMatches() bool {
	g := s.Generated
	return g != nil && s.Plan.independentRoute() && g.Author == s.Plan.Route.Author && g.Reviewer == s.Plan.Route.Reviewer && g.Session != "" && g.ReviewSession != "" && g.Session != g.ReviewSession
}
