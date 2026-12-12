// Package delivery reconciles a single explicitly granted GitHub draft publication.
package delivery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"strings"
	"time"

	"oro/internal/mission/store"
	"oro/internal/mission/wire"
)

// Required binds a check name to its approved GitHub App.
type Required struct {
	Name  string `json:"name"`
	AppID int    `json:"app_id"`
}

// Grant is the owner's complete publication and required-check policy.
type Grant struct {
	Version   int        `json:"version"`
	Mission   string     `json:"mission"`
	Revision  int        `json:"revision"`
	Digest    string     `json:"digest"`
	Repo      string     `json:"repo"`
	RepoID    int        `json:"repo_id"`
	Actor     int        `json:"actor_id"`
	Base      string     `json:"base"`
	BaseOID   string     `json:"base_oid"`
	Candidate string     `json:"candidate"`
	Checks    []Required `json:"checks"`
}

func (g Grant) branch() string { return fmt.Sprintf("oro/mission/%s/r%d", g.Mission, g.Revision) }
func (g Grant) marker() string {
	return fmt.Sprintf("<!-- oro %s r%d %s %s -->", g.Mission, g.Revision, g.Digest, g.Candidate)
}

var (
	oid        = regexp.MustCompile("^[a-f0-9]{40}$")
	digest     = regexp.MustCompile("^[a-f0-9]{64}$")
	missionID  = regexp.MustCompile("^[a-f0-9]{32}$")
	repository = regexp.MustCompile("^[A-Za-z0-9-]+/[A-Za-z0-9_-][A-Za-z0-9._-]*$")
	refName    = regexp.MustCompile("^[A-Za-z0-9_][A-Za-z0-9_./-]*$")
)

func (g Grant) validate() error {
	if g.Version != 1 || !missionID.MatchString(g.Mission) || g.Revision < 1 || !digest.MatchString(g.Digest) || !repository.MatchString(g.Repo) || g.RepoID < 1 || g.Actor < 1 || !oid.MatchString(g.BaseOID) || !oid.MatchString(g.Candidate) || g.BaseOID == g.Candidate {
		return errors.New("invalid publication identity")
	}
	return g.validatePolicy()
}
func (g Grant) validatePolicy() error {
	if !refName.MatchString(g.Base) || strings.Contains(g.Base, "..") || strings.HasSuffix(g.Base, ".") || g.Base == g.branch() {
		return errors.New("invalid target branch")
	}
	for part := range strings.SplitSeq(g.Base, "/") {
		if part == "" || strings.HasPrefix(part, ".") || strings.HasSuffix(part, ".lock") {
			return errors.New("invalid branch component")
		}
	}
	return g.validateChecks()
}
func (g Grant) validateChecks() error {
	if g.Checks == nil || len(g.Checks) > 100 {
		return errors.New("supply an explicit list of up to 100 required checks")
	}
	seen := map[string]bool{}
	for _, c := range g.Checks {
		if c.AppID <= 0 || strings.TrimSpace(c.Name) == "" || seen[c.Name] {
			return errors.New("invalid or duplicate required check")
		}
		seen[c.Name] = true
	}
	return nil
}

// Parse rejects missing, duplicate, extra and ambiguous grant fields.
func Parse(data []byte) (Grant, error) {
	var g Grant
	if err := wire.Validate[Grant](data); err != nil {
		return g, fmt.Errorf("grant shape: %w", err)
	}
	if err := json.Unmarshal(data, &g); err != nil {
		return g, fmt.Errorf("decode grant: %w", err)
	}
	return g, g.validate()
}

type identity struct {
	ID int `json:"id"`
}
type branch struct {
	Ref  string   `json:"ref"`
	SHA  string   `json:"sha"`
	Repo identity `json:"repo"`
}
type pull struct {
	Number int      `json:"number"`
	State  string   `json:"state"`
	Draft  bool     `json:"draft"`
	Body   string   `json:"body"`
	URL    string   `json:"html_url"`
	User   identity `json:"user"`
	Head   branch   `json:"head"`
	Base   branch   `json:"base"`
}
type run struct {
	ID         int      `json:"id"`
	Name       string   `json:"name"`
	App        identity `json:"app"`
	Head       string   `json:"head_sha"`
	Status     string   `json:"status"`
	Conclusion string   `json:"conclusion"`
	URL        string   `json:"html_url"`
}

type remote interface {
	observe() (string, error)
	push() error
	pulls() ([]pull, error)
	create() error
	runs() ([]run, error)
}

// Receipt is the last durable observation, scoped to a specific local proof.
type Receipt struct {
	Grant      Grant  `json:"grant"`
	Proof      string `json:"snapshot_sha256"`
	Phase      string `json:"phase"`
	Branch     string `json:"branch"`
	Number     int    `json:"number,omitempty"`
	URL        string `json:"url,omitempty"`
	Checks     []run  `json:"checks"`
	ObservedAt string `json:"observed_at,omitempty"`
}

func (g Grant) identify(prs []pull, number int) (pull, error) {
	if len(prs) != 1 {
		ids := make([]int, len(prs))
		for i, p := range prs {
			ids[i] = p.Number
		}
		return pull{}, fmt.Errorf("expected one draft, observed %v", ids)
	}
	p := prs[0]
	if p.Number <= 0 || number != 0 && p.Number != number || p.State != "open" || !p.Draft || p.User.ID != g.Actor || !strings.Contains(p.Body, g.marker()) ||
		p.URL != fmt.Sprintf("https://github.com/%s/pull/%d", g.Repo, p.Number) ||
		p.Head != (branch{g.branch(), g.Candidate, identity{g.RepoID}}) || p.Base != (branch{g.Base, g.BaseOID, identity{g.RepoID}}) {
		return pull{}, fmt.Errorf("PR #%d no longer matches publication authority", p.Number)
	}
	return p, nil
}

func (g Grant) required(r remote) ([]run, error) {
	verified := []run{}
	if len(g.Checks) == 0 {
		return verified, nil
	}
	runs, err := r.runs()
	if err != nil {
		return nil, err
	}
	for _, want := range g.Checks {
		var match run
		for _, got := range runs {
			if got.Name != want.Name {
				continue
			}
			if match.ID != 0 || got.ID <= 0 || got.Head != g.Candidate || got.App.ID != want.AppID || got.Status != "completed" || got.Conclusion != "success" || got.URL == "" {
				return nil, fmt.Errorf("pending, conflicting or unsuccessful check %q", want.Name)
			}
			match = got
		}
		if match.ID == 0 {
			return nil, fmt.Errorf("missing check %q", want.Name)
		}
		verified = append(verified, match)
	}
	return verified, nil
}

type journal struct {
	root    string
	seq     int64
	receipt Receipt
}

func (j *journal) save(ctx context.Context, phase string) error {
	next := j.receipt
	next.Phase = phase
	data, err := json.Marshal(next)
	if err != nil {
		return fmt.Errorf("encode delivery: %w", err)
	}
	if j.seq == 0 {
		err = store.Create(ctx, j.root, next.Grant.Mission, data)
	} else {
		err = store.Commit(ctx, j.root, next.Grant.Mission, j.seq, data)
	}
	if err != nil {
		return fmt.Errorf("record delivery: %w", err)
	}
	j.receipt = next
	j.seq++
	return nil
}

func openJournal(ctx context.Context, root string, g Grant, proof string) (journal, error) {
	j := journal{root: root, receipt: Receipt{Grant: g, Proof: proof, Branch: g.branch(), Phase: "new"}}
	if _, err := os.Lstat(filepath.Join(root, g.Mission)); !errors.Is(err, os.ErrNotExist) {
		seq, data, err := store.Load(ctx, root, g.Mission)
		if err != nil {
			return journal{}, fmt.Errorf("read delivery: %w", err)
		}
		var prior Receipt
		if json.Unmarshal(data, &prior) != nil || !reflect.DeepEqual(g, prior.Grant) || proof != prior.Proof || prior.Branch != g.branch() {
			return journal{}, errors.New("grant or local evidence changed")
		}
		j.seq, j.receipt = seq, prior
	}
	return j, nil
}

func stopDelivery(ctx context.Context, root string, g Grant, proof string, r remote) (Receipt, error) {
	j, err := openJournal(ctx, root, g, proof)
	if err != nil {
		return Receipt{}, err
	}
	switch j.receipt.Phase {
	case "stopped", "awaiting_ci", "delivered":
		return j.receipt, nil
	case "pushing", "creating":
	default:
		return j.receipt, errors.New("no known publication intent")
	}
	if err := confirm(r, g); err != nil {
		return j.receipt, err
	}
	if j.receipt.Phase == "creating" {
		pulls, err := r.pulls()
		if err != nil {
			return j.receipt, err
		}
		pr, err := g.identify(pulls, j.receipt.Number)
		if err != nil {
			return j.receipt, err
		}
		j.receipt.Number, j.receipt.URL = pr.Number, pr.URL
	}
	j.receipt.ObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
	err = j.save(ctx, "stopped")
	return j.receipt, err
}

func reconcile(ctx context.Context, root string, g Grant, proof string, r remote, fence func() error) (Receipt, error) {
	j, err := openJournal(ctx, root, g, proof)
	if err != nil {
		return Receipt{}, err
	}
	err = j.advance(ctx, r, fence)
	return j.receipt, err
}

func (j *journal) branch(ctx context.Context, r remote, fence func() error) error {
	head, err := r.observe()
	if err != nil {
		return err
	}
	if head == j.receipt.Grant.Candidate {
		return nil
	}
	if head != "" {
		return errors.New("remote branch differs from grant")
	}
	if j.receipt.Phase != "new" {
		return errors.New("ref absent after intent, reconcile without retrying push")
	}
	if err := j.save(ctx, "pushing"); err != nil {
		return err
	}
	if err := fence(); err != nil {
		return err
	}
	if err := r.push(); err != nil {
		return err
	}
	return confirm(r, j.receipt.Grant)
}
func (j *journal) draft(ctx context.Context, r remote, fence func() error) ([]pull, error) {
	prs, err := r.pulls()
	if err != nil || len(prs) > 0 {
		return prs, err
	}
	if j.receipt.Phase != "new" && j.receipt.Phase != "pushing" {
		return nil, errors.New("draft request uncertain, retry read-back only")
	}
	if err := confirm(r, j.receipt.Grant); err != nil {
		return nil, err
	}
	if err := j.save(ctx, "creating"); err != nil {
		return nil, err
	}
	if err := fence(); err != nil {
		return nil, err
	}
	if err := r.create(); err != nil {
		return nil, err
	}
	return r.pulls()
}
func (j *journal) advance(ctx context.Context, r remote, fence func() error) error {
	g := j.receipt.Grant
	if err := j.branch(ctx, r, fence); err != nil {
		return err
	}
	prs, err := j.draft(ctx, r, fence)
	if err != nil {
		return err
	}
	p, err := g.identify(prs, j.receipt.Number)
	if err != nil {
		return err
	}
	if j.receipt.Number == 0 {
		j.receipt.Number, j.receipt.URL = p.Number, p.URL
		if err := j.save(ctx, "awaiting_ci"); err != nil {
			return err
		}
	}
	if err := fence(); err != nil {
		return err
	}
	checks, err := g.required(r)
	if err != nil {
		return err
	}
	prs, err = r.pulls()
	if err != nil {
		return err
	}
	if _, err := g.identify(prs, p.Number); err != nil {
		return err
	}
	if err := confirm(r, g); err != nil {
		return err
	}
	if err := fence(); err != nil {
		return err
	}
	j.receipt.Checks = checks
	j.receipt.ObservedAt = time.Now().UTC().Format(time.RFC3339Nano)
	return j.save(ctx, "delivered")
}

func confirm(r remote, g Grant) error {
	head, err := r.observe()
	if err != nil {
		return err
	}
	if head != g.Candidate {
		return errors.New("head changed during publication")
	}
	return nil
}
