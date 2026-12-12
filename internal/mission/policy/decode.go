package policy

import (
	"encoding/json"
	"fmt"
)

// Decode reads one complete replay case.
func Decode(data []byte) (Case, error) {
	if err := validateKeys(data); err != nil {
		return Case{}, err
	}
	var c Case
	if err := json.Unmarshal(data, &c); err != nil {
		return Case{}, fmt.Errorf("decode case: %w", err)
	}
	return c, nil
}
