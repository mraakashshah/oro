package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"oro/internal/mission/runner"
	"oro/internal/mission/store"
)

// A control transaction must be able to fence a process holding the effect lock.
func (l Local) control(ctx context.Context, s Snapshot, action string) (Snapshot, error) {
	if action == "cancel" {
		if s.State == "cancelled" {
			return s, nil
		}
		if s.State == "reviewed_local" || s.State == "stopping" {
			return l.stopPublication(ctx, s)
		}
		s.State = "cancelled"
	} else {
		switch s.State {
		case "paused":
			return s, nil
		case "proof_pending", "stopping", "refuted", "cancelled", "needs_attention", "reviewed_local":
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

// Publication is the last local receipt. It makes no remote freshness assertion.
type Publication struct {
	Phase      string `json:"phase"`
	URL        string `json:"url,omitempty"`
	Branch     string `json:"branch,omitempty"`
	ObservedAt string `json:"observed_at,omitempty"`
}

// Publication reads the private publisher journal without a token.
func (l Local) Publication(ctx context.Context, s Snapshot) (*Publication, error) {
	root := filepath.Join(l.Root, s.ID, "delivery")
	if _, err := os.Lstat(filepath.Join(root, s.ID)); errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	_, data, err := store.Load(ctx, root, s.ID)
	if err != nil {
		return nil, fmt.Errorf("publication journal: %w", err)
	}
	var r Publication
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("publication receipt: %w", err)
	}
	return &r, nil
}

func (l Local) stopPublication(ctx context.Context, s Snapshot) (Snapshot, error) {
	// Fence the publisher before reading its last intent. A request already in
	// flight must have a durable intent before the publisher checks this fence.
	if s.State != "stopping" {
		s.State = "stopping"
		s.Generation++
		next, err := l.save(ctx, s)
		if err != nil {
			return Snapshot{}, err
		}
		s = next
	}
	r, err := l.Publication(ctx, s)
	if err != nil {
		return Snapshot{}, err
	}
	if r != nil && r.Phase != "stopped" && r.Phase != "delivered" && r.Phase != "awaiting_ci" {
		return s, nil
	}
	s.State = "cancelled"
	return l.save(ctx, s)
}
