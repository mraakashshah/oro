// Package qualification assesses independent benchmark observations against Appendix B.
package qualification

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"oro/internal/mission/wire"
)

var (
	digest  = regexp.MustCompile("^[a-f0-9]{64}$")
	key     = regexp.MustCompile("^[A-Za-z0-9][A-Za-z0-9._-]*$")
	repo    = regexp.MustCompile("^[a-z0-9-]+/[a-z0-9._-]+$")
	drillID = regexp.MustCompile(`^Q(0[1-9]|1\d|20)$`)
)

// Manifest pins both configurations before any issue is attempted.
type Manifest struct {
	Version     int     `json:"version"`
	Mode        string  `json:"mode"`
	Environment string  `json:"environment"`
	Fixed       string  `json:"fixed"`
	Routed      string  `json:"routed"`
	Issues      []Issue `json:"issues"`
}

// Issue identifies the immutable inputs common to both arms.
type Issue struct {
	ID       string `json:"id"`
	Repo     string `json:"repo"`
	Category string `json:"category"`
	Request  string `json:"request"`
	Truth    string `json:"truth"`
	Hidden   string `json:"hidden"`
}

// Frozen is the external commitment retained by the assessor.
type Frozen struct {
	Digest string `json:"digest"`
	Mode   string `json:"mode"`
	Total  int    `json:"total"`
}

// Results indexes the independently retained evidence by issue and drill.
type Results struct {
	Manifest string  `json:"manifest"`
	Assessor string  `json:"assessor"`
	Pairs    []Pair  `json:"pairs"`
	Drills   []Drill `json:"drills"`
}

// Pair retains all interventions and both terminal outcomes.
type Pair struct {
	ID     string  `json:"id"`
	Routed Outcome `json:"routed"`
	Fixed  Outcome `json:"fixed"`
}

// Outcome includes the raw assessment digest even on abandonment.
type Outcome struct {
	State   string `json:"state"`
	Rescue  string `json:"rescue"`
	Receipt string `json:"receipt"`
}

// Drill records one required qualification scenario.
type Drill struct {
	ID      string `json:"id"`
	State   string `json:"state"`
	Receipt string `json:"receipt"`
}

// Report summarizes the supplied evidence. It grants no release authority.
type Report struct {
	Frozen
	Results
	Delivered       int  `json:"delivered"`
	Baseline        int  `json:"baseline"`
	Rescues         int  `json:"rescues"`
	Incorrect       int  `json:"incorrect_successes"`
	Passed          int  `json:"drills_passed"`
	MeetsThresholds bool `json:"meets_thresholds"`
}

func decode[T any](data []byte, target *T) error {
	if err := wire.Validate[T](data); err != nil {
		return fmt.Errorf("invalid benchmark: %w", err)
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("decode benchmark: %w", err)
	}
	return nil
}

func (m Manifest) validate() error {
	if m.Version != 1 || (m.Mode != "holdout" && m.Mode != "rehearsal") || !digest.MatchString(m.Environment) || !digest.MatchString(m.Fixed) || !digest.MatchString(m.Routed) || m.Fixed == m.Routed {
		return errors.New("invalid benchmark version, mode, environment or configurations")
	}
	if len(m.Issues) != 30 {
		return errors.New("expected 30 issues")
	}
	return m.strata()
}

func (m Manifest) strata() error {
	repos := map[string]int{}
	ids := map[string]bool{}
	requests := map[string]bool{}
	categories := map[string]int{"parsing": 0, "serialization": 0, "errors": 0, "compatibility": 0, "state": 0}
	for _, i := range m.Issues {
		_, known := categories[i.Category]
		if !known || !key.MatchString(i.ID) || !repo.MatchString(i.Repo) || ids[i.ID] || requests[i.Request] {
			return fmt.Errorf("invalid or duplicate issue %q", i.ID)
		}
		if !digest.MatchString(i.Request) || !digest.MatchString(i.Truth) || !digest.MatchString(i.Hidden) {
			return fmt.Errorf("missing issue commitment %q", i.ID)
		}
		ids[i.ID], requests[i.Request] = true, true
		categories[i.Category]++
		repos[i.Repo]++
	}
	for name, n := range repos {
		if n != 10 {
			return fmt.Errorf("expected ten issues for %s", name)
		}
	}
	for name, n := range categories {
		if n == 0 {
			return fmt.Errorf("missing category %s", name)
		}
	}
	return nil
}

// Freeze commits to the exact input bytes including whitespace.
func Freeze(data []byte) (Frozen, error) {
	var m Manifest
	if err := decode(data, &m); err != nil {
		return Frozen{}, err
	}
	if err := m.validate(); err != nil {
		return Frozen{}, err
	}
	return Frozen{Digest: fmt.Sprintf("%x", sha256.Sum256(data)), Mode: m.Mode, Total: len(m.Issues)}, nil
}

type receipts map[string]bool

func (seen receipts) admit(hash string) bool {
	if !digest.MatchString(hash) || seen[hash] {
		return false
	}
	seen[hash] = true
	return true
}

func (r *Report) gradePairs(issues []Issue, seen receipts) error {
	pending := map[string]bool{}
	for _, i := range issues {
		pending[i.ID] = true
	}
	for _, pair := range r.Pairs {
		if !pending[pair.ID] {
			return fmt.Errorf("unexpected issue %q", pair.ID)
		}
		delete(pending, pair.ID)
		for _, out := range []Outcome{pair.Routed, pair.Fixed} {
			if !seen.admit(out.Receipt) {
				return fmt.Errorf("invalid or reused receipt for %s", pair.ID)
			}
			switch out.State {
			case "incorrect_success":
				r.Incorrect++
			case "delivered", "failed", "blocked", "abandoned":
			default:
				return fmt.Errorf("unknown outcome for %s", pair.ID)
			}
		}
		if pair.Routed.State == "delivered" {
			r.Delivered++
		}
		if pair.Fixed.State == "delivered" {
			r.Baseline++
		}
		if pair.Routed.Rescue != "" {
			r.Rescues++
		}
	}
	if len(pending) != 0 {
		return errors.New("incomplete paired outcomes")
	}
	return nil
}

func (r *Report) gradeDrills(seen receipts) error {
	if len(r.Drills) != 20 {
		return errors.New("require Q01 through Q20")
	}
	ids := map[string]bool{}
	for _, d := range r.Drills {
		if !drillID.MatchString(d.ID) || ids[d.ID] || !seen.admit(d.Receipt) {
			return fmt.Errorf("invalid or duplicate drill %q", d.ID)
		}
		ids[d.ID] = true
		switch d.State {
		case "pass":
			r.Passed++
		case "fail", "blocked":
		default:
			return fmt.Errorf("unknown drill outcome %s", d.ID)
		}
	}
	return nil
}

// Assess refuses incomplete evidence and keeps blocked issues in both denominators.
func Assess(manifest, results []byte, expected string) (Report, error) {
	frozen, err := Freeze(manifest)
	if err != nil {
		return Report{}, err
	}
	if frozen.Digest != expected {
		return Report{}, errors.New("frozen manifest changed")
	}
	var m Manifest
	if err := json.Unmarshal(manifest, &m); err != nil {
		return Report{}, fmt.Errorf("read issues: %w", err)
	}
	r := Report{Frozen: frozen}
	if err := decode(results, &r.Results); err != nil {
		return Report{}, err
	}
	if r.Manifest != expected || strings.TrimSpace(r.Assessor) == "" {
		return Report{}, errors.New("missing assessor or mismatched commitment")
	}
	seen := receipts{}
	if err := r.gradePairs(m.Issues, seen); err != nil {
		return Report{}, err
	}
	if err := r.gradeDrills(seen); err != nil {
		return Report{}, err
	}
	r.MeetsThresholds = r.Mode == "holdout" && r.Delivered >= 24 && r.Rescues <= 3 && r.Incorrect == 0 && r.Passed == 20 && r.Delivered >= r.Baseline
	return r, nil
}
