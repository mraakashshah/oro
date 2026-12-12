package main

import "github.com/spf13/cobra"

func newMissionProofCmd() *cobra.Command {
	return &cobra.Command{Use: "proof ID", Short: "Rebuild both commits and compare observed evidence without model calls", Args: cobra.ExactArgs(1), RunE: func(cmd *cobra.Command, args []string) error {
		l, err := localMission()
		if err != nil {
			return err
		}
		s, err := l.Recheck(cmd.Context(), args[0])
		return missionResponse(cmd, s, err)
	}}
}
