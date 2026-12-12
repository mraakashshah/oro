package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/spf13/cobra"
)

func newMissionShadowCmd() *cobra.Command {
	var files, digests []string
	cmd := &cobra.Command{Use: "shadow --file CASES.json [--digest APPROVAL]", Short: "Preview or run an isolated paired model evaluation", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if len(files) != 1 || len(digests) > 1 {
			return errors.New("expected one manifest and at most one approval")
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
		if len(digests) > 0 {
			digest = digests[0]
		}
		report, err := l.Shadow(cmd.Context(), data, digest)
		if err != nil {
			return fmt.Errorf("shadow: %w", err)
		}
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
			return fmt.Errorf("write shadow report: %w", err)
		}
		return nil
	}}
	cmd.Flags().StringArrayVar(&files, "file", nil, "Frozen paired evaluation manifest")
	cmd.Flags().StringArrayVar(&digests, "digest", nil, "Approve both role assignments for this digest")
	return cmd
}
