package policy

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
)

// Exact identities supported by the no-tools adapter.
const (
	Sonnet   = "claude-sonnet-5-5"
	Opus     = "claude-opus-5-5"
	Registry = "claude-sonnet-5-5+claude-opus-5-5/no-tools/v2"
)

// Pair compares both author/reviewer assignments on one independent issue family.
// Each outcome includes independent acceptance of the first submitted patch.
type Pair struct {
	Family string `json:"family"`
	Sonnet string `json:"sonnet"`
	Opus   string `json:"opus"`
}

// Cohort pins the paired assessment inputs.
type Cohort struct {
	Version string `json:"registry"`
	Domain  string `json:"domain"`
	Risk    string `json:"risk"`
	Harness string `json:"harness"`
	Pairs   []Pair `json:"pairs"`
}

// Decision records the frozen basis for approval.
type Decision struct {
	Route    Route  `json:"route"`
	Registry string `json:"registry"`
	Domain   string `json:"domain"`
	Risk     string `json:"risk"`
	Basis    string `json:"basis"`
	Evidence string `json:"evidence,omitempty"`
	Families int    `json:"families"`
	Sonnet   int    `json:"sonnet_lower_ppm"`
	Opus     int    `json:"opus_lower_ppm"`
}

func lower(wins, total int) int {
	const z = 1.96
	n := float64(total)
	p := float64(wins) / n
	return int(math.Round(1e6 * (p + z*z/(2*n) - z*math.Sqrt((p*(1-p)+z*z/(4*n))/n)) / (1 + z*z/n)))
}

func (c Cohort) scores() (sonnet, opus int, err error) {
	seen := map[string]bool{}
	var wins [2]int
	for _, pair := range c.Pairs {
		if strings.TrimSpace(pair.Family) == "" || strings.TrimSpace(pair.Family) != pair.Family || seen[pair.Family] {
			return 0, 0, errors.New("require distinct issue families")
		}
		seen[pair.Family] = true
		for i, value := range []string{pair.Sonnet, pair.Opus} {
			switch value {
			case "pass":
				wins[i]++
			case "fail":
			case "critical":
				return 0, 0, errors.New("unresolved critical escape blocks promotion")
			default:
				return 0, 0, errors.New("incomplete paired observation")
			}
		}
	}
	return wins[0], wins[1], nil
}

// Choose freezes the entire independent pair before approval. A different
// registry or harness needs fresh evidence.
func Choose(domain, risk string, c *Cohort) (Decision, error) {
	if risk != "ordinary" {
		return Decision{}, errors.New("no qualified cross-family reviewer for this risk")
	}
	if domain != "single" && domain != "multi" {
		return Decision{}, errors.New("unsupported Go task domain")
	}
	d := Decision{Domain: domain, Risk: risk, Registry: Registry, Basis: "cold_start"}
	preferOpus := domain == "multi"
	if c != nil {
		if err := d.assess(c); err != nil {
			return Decision{}, err
		}
	}
	if d.Sonnet != d.Opus {
		preferOpus = d.Opus > d.Sonnet
	}
	d.Route = Route{Author: Sonnet, Reviewer: Opus}
	if preferOpus {
		d.Route = Route{Author: Opus, Reviewer: Sonnet}
	}
	return d, nil
}

func (d *Decision) assess(c *Cohort) error {
	if c.Version != Registry || c.Harness != "go-cli-v1" || c.Risk != d.Risk || c.Domain != d.Domain {
		return errors.New("evaluation does not match registry, harness or task")
	}
	a, b, err := c.scores()
	if err != nil {
		return err
	}
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("encode cohort: %w", err)
	}
	d.Evidence = fmt.Sprintf("%x", sha256.Sum256(data))
	d.Families = len(c.Pairs)
	if d.Families >= 30 {
		d.Basis = "paired"
		d.Sonnet, d.Opus = lower(a, d.Families), lower(b, d.Families)
	}
	return nil
}
