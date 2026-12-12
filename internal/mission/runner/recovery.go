package runner

import (
	"context"
	"fmt"
	"strings"
	"time"
)

// WithMission binds new containers to a committed journal intent.
func (d Docker) WithMission(id string, seq int64) Docker {
	d.mission, d.seq = id, seq
	return d
}

// CheckIdle includes stopped containers from earlier attempts. Recovery never retires them.
func (d Docker) CheckIdle(ctx context.Context, id string) error {
	if err := d.validate(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	cmd := d.command(ctx, "ps", "--all", "--quiet", "--no-trunc", "--filter", "label=oro.mission="+id)
	ids := bounded{limit: maxOutput}
	cmd.Stdout = &ids
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("cannot reconcile Docker context %s for mission %s: %w", d.Context, id, err)
	}
	if ids.buf.Len() > 0 {
		return fmt.Errorf("inspect retained mission containers in Docker context %s: %s", d.Context, strings.Join(strings.Fields(ids.buf.String()), ", "))
	}
	return nil
}
