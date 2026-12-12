package app

import (
	"context"
	"errors"
	"fmt"

	"oro/internal/mission/runner"
)

// A control transaction must be able to fence a process holding the effect lock.
func (l Local) control(ctx context.Context, s Snapshot, action string) (Snapshot, error) {
	if action == "cancel" {
		if s.State == "cancelled" {
			return s, nil
		}
		s.State = "cancelled"
	} else {
		switch s.State {
		case "paused":
			return s, nil
		case "refuted", "cancelled", "needs_attention", "reviewed_local":
			return Snapshot{}, errors.New("cannot pause a terminal result")
		}
		s.Prior = s.State
		s.State = "paused"
	}
	s.Generation++
	return l.save(ctx, s)
}

type fenced struct {
	executor
	local Local
	id    string
	seq   int64
}

func (f fenced) current(ctx context.Context) error {
	s, err := f.local.load(ctx, f.id)
	if err != nil {
		return err
	}
	if s.Seq != f.seq {
		return errors.New("mission superseded")
	}
	return nil
}

// Build checks the journal immediately before dispatch.
func (f fenced) Build(ctx context.Context, repo, oid string) (runner.Artifact, error) {
	if err := f.current(ctx); err != nil {
		return runner.Artifact{}, err
	}
	out, err := f.executor.Build(ctx, repo, oid)
	if err != nil {
		return out, fmt.Errorf("build: %w", err)
	}
	return out, nil
}

// Test checks the journal immediately before dispatch.
func (f fenced) Test(ctx context.Context, repo, oid string) error {
	if err := f.current(ctx); err != nil {
		return err
	}
	if err := f.executor.Test(ctx, repo, oid); err != nil {
		return fmt.Errorf("test: %w", err)
	}
	return nil
}

// Run checks the journal immediately before dispatch.
func (f fenced) Run(ctx context.Context, a runner.Artifact, args []string, input []byte) (runner.Result, error) {
	if err := f.current(ctx); err != nil {
		return runner.Result{}, err
	}
	out, err := f.executor.Run(ctx, a, args, input)
	if err != nil {
		return out, fmt.Errorf("run: %w", err)
	}
	return out, nil
}
