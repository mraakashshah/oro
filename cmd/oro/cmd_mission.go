package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"oro/internal/mission/policy"

	"github.com/spf13/cobra"
)

func newMissionCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "mission", Short: "Inspect mission routing and verification"}
	cmd.AddCommand(newMissionProjectCmd(), newMissionReplayCmd(), newMissionPublishCmd(), newMissionTeamCmd(), newMissionQualifyCmd(), newMissionShadowCmd(), newMissionProofCmd(), newMissionDiscoverCmd(),
		missionAction("approve", "Approve an exact proposal"),
		missionAction("run", "Test the approved candidate in isolation"),
		missionAction("status", "Read the latest local snapshot"),
		missionAction("inspect", "Inspect the proposal and evidence"),
		missionAction("pause", "Fence the running mission until explicit resume"),
		missionAction("cancel", "Fence all future mission work"),
		missionAction("resume", "Retry a blocked local check"),
		missionAction("verify", "Recheck the pinned commit"),
	)
	return cmd
}

func newMissionReplayCmd() *cobra.Command {
	return missionReplayCommand(readReplayCase)
}

func missionReplayCommand(read func(string) ([]byte, error)) *cobra.Command {
	var files []string
	cmd := &cobra.Command{
		Use:   "replay --file CASE.json",
		Short: "Simulate model selection and evidence checks offline",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if len(files) != 1 || files[0] == "" {
				return errors.New("supply exactly one --file")
			}
			data, err := read(files[0])
			if err != nil {
				return err
			}
			c, err := policy.Decode(data)
			if err != nil {
				return fmt.Errorf("invalid_case: %w", err)
			}
			if err := json.NewEncoder(cmd.OutOrStdout()).Encode(policy.Replay(c)); err != nil {
				return fmt.Errorf("write replay: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&files, "file", nil, "Path to one local replay case")
	return cmd
}
