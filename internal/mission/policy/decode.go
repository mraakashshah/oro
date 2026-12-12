package policy

import (
	"encoding/json"
	"errors"
	"fmt"
	"regexp"

	"oro/internal/mission/wire"
)

// MaxCaseBytes bounds both the CLI reader and the offline decoder.
const MaxCaseBytes = 65536

// Decode reads one complete replay case.
func Decode(data []byte) (Case, error) {
	if len(data) > MaxCaseBytes {
		return Case{}, errors.New("replay case exceeds size limit")
	}
	if err := wire.Validate[Case](data); err != nil {
		return Case{}, err
	}
	var c Case
	if err := json.Unmarshal(data, &c); err != nil {
		return Case{}, fmt.Errorf("decode case: %w", err)
	}
	if c.Version != 1 || (c.Risk != "ordinary" && c.Risk != "high") {
		return Case{}, errors.New("unsupported version or risk")
	}
	validID := regexp.MustCompile(`^[a-z][a-z0-9_-]{0,31}$`).MatchString
	if !validID(c.Candidate) {
		return Case{}, errors.New("invalid candidate")
	}
	if err := validateProfiles(c.Profiles, validID); err != nil {
		return Case{}, err
	}
	if err := validateEvidence(c, validID); err != nil {
		return Case{}, err
	}
	return c, nil
}

func validateProfiles(profiles []Profile, validID func(string) bool) error {
	seen := map[string]bool{"runner": true}
	for _, p := range profiles {
		if !validID(p.ID) || !validID(p.Family) || seen[p.ID] {
			return errors.New("invalid or duplicate profile identity")
		}
		seen[p.ID] = true
		if p.Rank < 0 || p.Rank > 100 {
			return errors.New("profile rank out of range")
		}
		if len(p.Roles) == 0 {
			return errors.New("profile requires a role")
		}
		roles := make(map[string]bool)
		for _, role := range p.Roles {
			if (role != "implement" && role != "review") || roles[role] {
				return errors.New("invalid or duplicate profile role")
			}
			roles[role] = true
		}
	}
	return nil
}

func validateEvidence(c Case, validID func(string) bool) error {
	if len(c.Required) == 0 {
		return errors.New("at least one behavioral check required")
	}
	pending := map[string]bool{"review": true}
	for _, id := range c.Required {
		if !validID(id) || pending[id] {
			return errors.New("invalid or duplicate required check")
		}
		pending[id] = true
	}
	for _, o := range c.Observations {
		if !pending[o.Check] {
			return errors.New("undeclared or duplicate observation")
		}
		delete(pending, o.Check)
		if !validID(o.Candidate) || !validID(o.Actor) {
			return errors.New("invalid observation identity")
		}
		if o.Outcome != "pass" && o.Outcome != "fail" && o.Outcome != "unknown" {
			return errors.New("unknown observation outcome")
		}
	}
	return nil
}
