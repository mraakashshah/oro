package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"oro/internal/mission/team"

	"github.com/spf13/cobra"
)

func newMissionDiscoverCmd() *cobra.Command {
	var files, digests []string
	cmd := &cobra.Command{Use: "discover --file REQUEST.json [--digest APPROVAL]", Short: "Preview source disclosure or draft two independent team plans", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if len(files) != 1 || len(digests) > 1 {
			return errors.New("expected one request and at most one approval")
		}
		data, err := readReplayCase(files[0])
		if err != nil {
			return err
		}
		l, err := localMission()
		if err != nil {
			return err
		}
		var digest string
		if len(digests) == 1 {
			digest = digests[0]
		}
		report, err := team.Discover(cmd.Context(), l.Repo, data, digest)
		if err != nil {
			return fmt.Errorf("discover: %w", err)
		}
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
			return fmt.Errorf("write discovery: %w", err)
		}
		return nil
	}}
	cmd.Flags().StringArrayVar(&files, "file", nil, "Public objective, constraints, allowed files and pinned environment")
	cmd.Flags().StringArrayVar(&digests, "digest", nil, "Approve sharing the exact objective and sources with designers and critic")
	return cmd
}
