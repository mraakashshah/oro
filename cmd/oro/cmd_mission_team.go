package main

import (
	"encoding/json"
	"fmt"

	"oro/internal/mission/team"

	"github.com/spf13/cobra"
)

func newMissionTeamCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "team", Short: "Plan disjoint Go tasks and verify the combined behavior"}
	cmd.AddCommand(teamAction("plan", "Inspect scope decisions, checks and parallel work"),
		teamAction("run", "Approve the exact plan, run tasks and check integration"),
		teamAction("status", "Read the last team checkpoint"))
	return cmd
}

func teamAction(action, short string) *cobra.Command {
	var file, digest string
	cmd := &cobra.Command{Use: action, Short: short, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		l, err := localMission()
		if err != nil {
			return err
		}
		var result any
		var data []byte
		if action != "status" {
			data, err = readReplayCase(file)
			if err != nil {
				return err
			}
		}
		switch action {
		case "status":
			result, err = team.Status(cmd.Context(), l, digest)
		case "plan":
			result, err = team.Plan(l.Repo, data)
		case "run":
			result, err = team.Run(cmd.Context(), l, data, digest)
		}
		if err != nil {
			return fmt.Errorf("team %s: %w", action, err)
		}
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(result); err != nil {
			return fmt.Errorf("team response: %w", err)
		}
		return nil
	}}
	if action != "status" {
		cmd.Flags().StringVar(&file, "file", "", "Private team specification (JSON)")
	}
	if action != "plan" {
		cmd.Flags().StringVar(&digest, "digest", "", "Full approved team plan digest")
	}
	return cmd
}
