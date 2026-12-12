package app

import (
	"context"
	"errors"
	"fmt"

	"oro/internal/mission/candidate"
	"oro/internal/mission/policy"
)

func (l Local) route(ctx context.Context, p *Plan) error {
	if p.Route == nil {
		if len(p.Files) > 0 || p.Cohort != nil || p.Risk != "" || p.Decision != nil {
			return errors.New("model settings require generation")
		}
		return nil
	}
	if p.Risk == "" {
		p.Risk = "ordinary"
	}
	domain := "single"
	if len(p.Files) > 1 {
		domain = "multi"
	}
	choice, err := policy.Choose(domain, p.Risk, p.Cohort)
	if err != nil {
		return fmt.Errorf("select model assignment: %w", err)
	}
	if len(p.Files) > 0 {
		if _, err := candidate.OriginalFiles(ctx, l.Repo, p.Base, p.Files); err != nil {
			return fmt.Errorf("approved files: %w", err)
		}
	}
	p.Route = &choice.Route
	p.Decision = &choice
	return nil
}
