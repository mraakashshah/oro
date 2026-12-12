package runner_test

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"os/exec"
	"strings"
	"testing"
	"time"

	"oro/internal/mission/runner"
)

func TestDockerReconciliation(t *testing.T) {
	d := dockerLab(t)
	var b [16]byte
	rand.Read(b[:])
	id := fmt.Sprintf("%x", b)
	d = d.WithMission(id, 17)
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	if err := d.CheckIdle(ctx, id); err != nil {
		t.Fatal(err)
	}
	binary := []byte("#!/bin/sh\nsleep 10\n")
	a := runner.Artifact{Binary: binary, SHA256: fmt.Sprintf("%x", sha256.Sum256(binary))}
	done := make(chan error, 1)
	runCtx, stop := context.WithCancel(ctx)
	defer func() { stop(); <-done }()
	go func() { _, err := d.Run(runCtx, a, nil, nil); done <- err }()
	for {
		out, err := exec.CommandContext(ctx, "docker", "--context", d.Context, "ps", "--no-trunc", "--quiet", "--filter", "label=oro.mission="+id, "--filter", "label=oro.seq=17").Output()
		if err != nil {
			t.Fatal(err)
		}
		container := strings.TrimSpace(string(out))
		if container != "" {
			for range 2 {
				if err := d.CheckIdle(ctx, id); err == nil || !strings.Contains(err.Error(), container) {
					t.Fatalf("expected retained container %s, got %v", container, err)
				}
			}
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
}
