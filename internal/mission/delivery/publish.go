package delivery

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/sys/unix"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
)

func outputMatches(out check.Output, actual check.Result) bool {
	return actual.Exit == out.Exit && actual.Stdout == fmt.Sprintf("%x", sha256.Sum256([]byte(out.Stdout))) && actual.Stderr == fmt.Sprintf("%x", sha256.Sum256([]byte(out.Stderr)))
}
func evidence(s app.Snapshot, g Grant) error {
	if s.Plan.Base != g.BaseOID || s.Before.Commit != g.BaseOID || s.After == nil || s.After.Commit != g.Candidate || len(s.Failures)+len(s.Before.Failures)+len(s.After.Failures) != 0 || s.Blocker != "" {
		return errors.New("candidate proof mismatch")
	}
	probes := s.Plan.Suite.Checks
	if len(probes) == 0 || len(probes) != len(s.Before.Results) || len(probes) != len(s.After.Results) || !digest.MatchString(s.Before.Artifact) || !digest.MatchString(s.After.Artifact) {
		return errors.New("missing verification evidence")
	}
	for _, p := range probes {
		if !outputMatches(p.Base, s.Before.Results[p.ID]) || !outputMatches(p.Want, s.After.Results[p.ID]) {
			return errors.New("probe evidence changed")
		}
	}
	return nil
}
func review(s app.Snapshot, g Grant, dir string) error {
	a := s.Generated
	route := s.Plan.Route
	if a == nil || a.Directory != dir || a.Commit != g.Candidate || route == nil || a.Author != route.Author || a.Reviewer != route.Reviewer || a.Author == a.Reviewer || a.Author == "" || a.Reviewer == "" || a.Session == "" || a.ReviewSession == "" || a.Session == a.ReviewSession {
		return errors.New("independent review mismatch")
	}
	return evidence(s, g)
}
func verify(ctx context.Context, s app.Snapshot, g Grant, dir string) error {
	if err := review(s, g, dir); err != nil {
		return err
	}
	cmd := exec.CommandContext(ctx, "git", "-C", dir, "rev-parse", "HEAD", "HEAD^{tree}", "HEAD^@", g.BaseOID+"^{tree}") //nolint:gosec // Validated immutable OIDs, private candidate directory.
	cmd.Env = gitEnv()
	out, err := cmd.Output()
	if err != nil || strings.Join(strings.Fields(string(out)), " ") != strings.Join([]string{g.Candidate, s.After.Tree, g.BaseOID, s.Before.Tree}, " ") {
		return errors.New("candidate commit, ancestry or tree changed")
	}
	return nil
}

// Publish reopens the proof under the mission lock and reconciles one grant.
// A non-nil error invalidates any claim of current freshness.
func Publish(ctx context.Context, l app.Local, g Grant) (Receipt, error) {
	if err := g.validate(); err != nil {
		return Receipt{}, err
	}
	dir := filepath.Join(l.Root, g.Mission)
	lock, err := os.Open(dir) // #nosec G304 -- Validated mission ID under the private state root.
	if err != nil {
		return Receipt{}, fmt.Errorf("mission directory: %w", err)
	}
	defer lock.Close()
	if err := unix.Flock(int(lock.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		return Receipt{}, fmt.Errorf("mission busy: %w", err)
	}
	return publishLocked(ctx, l, g, dir)
}

func publishLocked(ctx context.Context, l app.Local, g Grant, dir string) (Receipt, error) {
	s, err := l.Apply(ctx, g.Mission, "status", 0, "")
	if err != nil {
		return Receipt{}, fmt.Errorf("mission status: %w", err)
	}
	if s.Revision != g.Revision || s.Digest != g.Digest || (s.State != "reviewed_local" && s.State != "stopping") {
		return Receipt{}, errors.New("grant requires exact reviewed mission revision")
	}
	candidate := s.CandidateDir(l.Root)
	if s.State == "reviewed_local" {
		if err := verify(ctx, s, g, candidate); err != nil {
			return Receipt{}, err
		}
	}
	data, err := json.Marshal([]any{s.Plan, s.Before, s.After, s.Generated})
	if err != nil {
		return Receipt{}, fmt.Errorf("encode proof: %w", err)
	}
	token := os.Getenv("ORO_PUBLISH_TOKEN")
	if strings.TrimSpace(token) == "" {
		return Receipt{}, errors.New("dedicated ORO_PUBLISH_TOKEN required")
	}
	r := &github{ctx: ctx, grant: g, dir: candidate, token: token, client: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	root, proof := filepath.Join(dir, "delivery"), fmt.Sprintf("%x", sha256.Sum256(data))
	if s.State == "stopping" {
		receipt, err := stopDelivery(ctx, root, g, proof, r)
		if err != nil {
			return receipt, err
		}
		if _, err = l.Apply(ctx, s.ID, "cancel", 0, ""); err != nil {
			return receipt, fmt.Errorf("complete cancellation: %w", err)
		}
		return receipt, errors.New("publication cancelled")
	}
	return reconcile(ctx, root, g, proof, r, publicationFence(ctx, l, g, s, candidate))
}

func publicationFence(ctx context.Context, l app.Local, g Grant, s app.Snapshot, candidate string) func() error {
	return func() error {
		current, err := l.Apply(ctx, g.Mission, "status", 0, "")
		if err != nil || current.State != "reviewed_local" || current.Seq != s.Seq {
			return errors.New("mission changed or cancelled")
		}
		return verify(ctx, current, g, candidate)
	}
}
