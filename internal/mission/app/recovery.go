package app

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"oro/internal/mission/runner"
)

// Hold the directory lock across external effects. The journal CAS alone
// fences stale results but cannot prevent a duplicate container launch.
func (l Local) start(ctx context.Context, s Snapshot, action string) (Snapshot, error) {
	return l.locked(ctx, s, func() (Snapshot, error) {
		if s.State == "paused" {
			s.State, s.Prior = s.Prior, ""
			switch s.State {
			case "approved", "awaiting_decision", "awaiting_review":
				return l.save(ctx, s)
			}
		}
		return l.advance(ctx, s, action)
	})
}

func (l Local) locked(ctx context.Context, s Snapshot, run func() (Snapshot, error)) (Snapshot, error) {
	dir, err := os.Open(filepath.Join(l.Root, s.ID))
	if err != nil {
		return Snapshot{}, fmt.Errorf("open mission directory: %w", err)
	}
	defer dir.Close()
	if err := unix.Flock(int(dir.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return Snapshot{}, fmt.Errorf("mission %s busy or unavailable: %w", s.ID, err)
	}
	current, err := l.load(ctx, s.ID)
	if err != nil {
		return Snapshot{}, err
	}
	if current.Seq != s.Seq {
		return Snapshot{}, errors.New("mission advanced before lock acquisition")
	}
	return run()
}

func (l Local) advance(ctx context.Context, s Snapshot, action string) (Snapshot, error) {
	if action == "resume" {
		if s.State == "implementing" || s.State == "reviewing" {
			return l.halt(ctx, s, "interrupted "+s.State+" request has an unknown outcome. Inspect retained state and start a new proposal.")
		}
		if err := reconcile(ctx, l.sandbox(s), s.ID); err != nil {
			s.State = "blocked"
			s.Blocker = err.Error()
			return l.save(context.WithoutCancel(ctx), s)
		}
	}
	base := s.Digest == ""
	if action != "propose" {
		s.State = "validating"
		if base {
			s.State = "reproducing"
		}
		s.Blocker = ""
		s.After = nil
		s.Failures = []string{}
		saved, err := l.save(ctx, s)
		s = saved
		if err != nil {
			return Snapshot{}, err
		}
	}
	if !base && s.Plan.Route != nil && s.Generated == nil {
		generated, err := l.generate(ctx, s)
		s = generated
		if err != nil || s.State != "validating" {
			return s, err
		}
	}
	return l.observe(ctx, s, base)
}

func reconcile(ctx context.Context, d executor, id string) error {
	idle, ok := d.(interface {
		CheckIdle(context.Context, string) error
	})
	if !ok {
		return errors.New("executor cannot confirm retirement")
	}
	if err := idle.CheckIdle(ctx, id); err != nil {
		return fmt.Errorf("reconcile mission: %w", err)
	}
	return nil
}

func (l Local) sandbox(s Snapshot) executor {
	switch d := l.Executor.(type) {
	case nil:
		return runner.Docker{Context: s.Plan.Context, Image: s.Plan.Image}.WithMission(s.ID, s.Seq)
	case *runner.Docker:
		return d.WithMission(s.ID, s.Seq)
	case runner.Docker:
		return d.WithMission(s.ID, s.Seq)
	default:
		return l.Executor
	}
}
