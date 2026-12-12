// Package runner builds and exercises pinned Go CLI commits in disposable Linux containers.
package runner

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

// Docker selects a trusted context and a local, immutable Linux Go image ID.
type Docker struct {
	Context, Image string
	mission        string
	seq            int64
}

// Artifact binds executable bytes to a pinned source snapshot.
type Artifact struct {
	Commit, Tree, SHA256 string
	Binary               []byte
}

// Result contains raw process observations. Only the external checker decides a verdict.
type Result struct {
	ExitCode       int
	Stdout, Stderr []byte
}

type bounded struct {
	buf      bytes.Buffer
	limit    int
	overflow bool
}

func (b *bounded) Write(p []byte) (int, error) {
	if len(p) > b.limit-b.buf.Len() {
		b.overflow = true
		return 0, errors.New("output limit exceeded")
	}
	n, _ := b.buf.Write(p)
	return n, nil
}

func (d Docker) validate() error {
	if d.Context == "" {
		return errors.New("explicit Docker context required")
	}
	if ok, _ := regexp.MatchString("^sha256:[a-f0-9]{64}$", d.Image); !ok {
		return errors.New("pinned Docker image ID required")
	}
	return nil
}

// Build compiles the approved root Go package without running repository tests.
func (d Docker) Build(ctx context.Context, repo, commit string) (Artifact, error) {
	if err := d.validate(); err != nil {
		return Artifact{}, err
	}
	tree, payload, err := source(ctx, repo, commit)
	if err != nil {
		return Artifact{}, err
	}
	r, err := d.invoke(ctx, payload, maxBinary, `go -C src build -trimpath -buildvcs=false -o /tmp/program . >&2; test -s /tmp/program; cat /tmp/program`, nil)
	if err != nil {
		return Artifact{}, err
	}
	if r.ExitCode != 0 || len(r.Stdout) == 0 {
		return Artifact{}, fmt.Errorf("build failed (%d): %q", r.ExitCode, r.Stderr)
	}
	return Artifact{Commit: commit, Tree: tree, Binary: r.Stdout, SHA256: fmt.Sprintf("%x", sha256.Sum256(r.Stdout))}, nil
}

// Test runs the repository tests in a separate container from the build.
func (d Docker) Test(ctx context.Context, repo, commit string) error {
	if err := d.validate(); err != nil {
		return err
	}
	_, payload, err := source(ctx, repo, commit)
	if err != nil {
		return err
	}
	r, err := d.invoke(ctx, payload, maxOutput, `go -C src test -json -count=1 ./...`, nil)
	if err != nil {
		return err
	}
	if r.ExitCode != 0 {
		return fmt.Errorf("repository tests failed (%d): %q %q", r.ExitCode, r.Stdout, r.Stderr)
	}
	passed := false
	for line := range bytes.Lines(r.Stdout) {
		var event struct{ Action, Test string }
		if err := json.Unmarshal(line, &event); err != nil {
			return fmt.Errorf("repository test event: %w", err)
		}
		switch event.Action {
		case "pass":
			passed = passed || event.Test != ""
		case "fail", "skip":
			if event.Action == "skip" && event.Test == "" {
				continue
			}
			return fmt.Errorf("repository test %q: %s", event.Test, event.Action)
		}
	}
	if !passed {
		return errors.New("repository reported no passing tests")
	}
	return nil
}

// Run supplies one input to one fresh container without mounting the working copy.
func (d Docker) Run(ctx context.Context, a Artifact, args []string, stdin []byte) (Result, error) {
	if err := d.validate(); err != nil {
		return Result{}, err
	}
	if len(a.Binary) == 0 || len(a.Binary) > maxBinary || a.SHA256 != fmt.Sprintf("%x", sha256.Sum256(a.Binary)) {
		return Result{}, errors.New("invalid artifact digest or size")
	}
	if len(stdin) > maxSource {
		return Result{}, errors.New("stdin limit exceeded")
	}
	input, err := archive([]entry{{"program", a.Binary, 0o700}, {"input", stdin, 0o600}})
	if err != nil {
		return Result{}, err
	}
	return d.invoke(ctx, input, maxOutput, `exec ./src/program "$@" <src/input`, args)
}

func (d Docker) command(ctx context.Context, args ...string) *exec.Cmd {
	return exec.CommandContext(ctx, "docker", append([]string{"--context", d.Context}, args...)...) //nolint:gosec // Fixed Docker subcommands, literal argv, no host shell.
}

func (d Docker) invoke(ctx context.Context, input []byte, limit int, script string, args []string) (r Result, err error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	flags := []string{"create"}
	if d.mission != "" {
		flags = append(flags, "--label", "oro.mission="+d.mission, "--label", fmt.Sprintf("oro.seq=%d", d.seq))
	}
	flags = append(flags, "--pull=never", "-i", "--network=none", "--read-only", "--user=65534:65534", "--cap-drop=ALL", "--security-opt=no-new-privileges",
		"--memory=1g", "--pids-limit=128", "--log-driver=none", "--tmpfs=/tmp:rw,exec,nosuid,nodev,size=768m", "--workdir=/tmp",
		"-e", "HOME=/tmp", "-e", "LC_ALL=C", "-e", "GOTOOLCHAIN=local", "-e", "CGO_ENABLED=0", "-e", "GOPROXY=off", "--entrypoint=/bin/sh", d.Image,
		"-ec", "mkdir src; tar -C src -xf -; "+script, "runner")
	out, err := d.command(ctx, append(flags, args...)...).Output()
	if err != nil {
		return Result{}, fmt.Errorf("create sandbox: %w", err)
	}
	id := strings.TrimSpace(string(out))
	if ok, _ := regexp.MatchString("^[a-f0-9]{64}$", id); !ok {
		return Result{}, errors.New("sandbox identity unavailable")
	}
	defer func() {
		cleanup, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		if e := d.command(cleanup, "rm", "-f", id).Run(); e != nil {
			err = errors.Join(err, fmt.Errorf("retire sandbox %s: %w", id, e))
		}
	}()
	cmd := d.command(ctx, "start", "-ai", id)
	stdout, stderr := bounded{limit: limit}, bounded{limit: maxOutput}
	cmd.Stdin, cmd.Stdout, cmd.Stderr = bytes.NewReader(input), &stdout, &stderr
	runErr := cmd.Run()
	if stdout.overflow || stderr.overflow {
		return Result{}, errors.New("sandbox output limit exceeded")
	}
	var exit *exec.ExitError
	if runErr != nil && !errors.As(runErr, &exit) {
		return Result{}, fmt.Errorf("start %s: %w", id, runErr)
	}
	status, err := d.command(ctx, "inspect", "--format", "{{.State.Status}} {{.State.ExitCode}} {{.State.OOMKilled}} {{.State.Error}}", id).Output()
	if err != nil {
		return Result{}, fmt.Errorf("observe sandbox %s: %w", id, err)
	}
	code := cmd.ProcessState.ExitCode()
	if strings.TrimSpace(string(status)) != fmt.Sprintf("exited %d false", code) {
		return Result{}, fmt.Errorf("unconfirmed exit %d for %s: %q", code, id, status)
	}
	return Result{ExitCode: code, Stdout: stdout.buf.Bytes(), Stderr: stderr.buf.Bytes()}, nil
}
