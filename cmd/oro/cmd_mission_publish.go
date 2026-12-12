package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"oro/internal/mission/delivery"

	"github.com/spf13/cobra"
)

func newMissionPublishCmd() *cobra.Command {
	var files []string
	cmd := &cobra.Command{
		Use: "publish ID --grant FILE", Short: "Publish or reconcile one authorized private GitHub draft", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(files) != 1 || files[0] == "" {
				return errors.New("supply exactly one --grant")
			}
			data, err := readReplayCase(files[0])
			if err != nil {
				return err
			}
			g, err := delivery.Parse(data)
			if err != nil {
				return fmt.Errorf("publication grant: %w", err)
			}
			if g.Mission != args[0] {
				return errors.New("mission ID differs from grant")
			}
			l, err := localMission()
			if err != nil {
				return err
			}
			receipt, err := delivery.Publish(cmd.Context(), l, g)
			if err != nil && receipt.Phase == "" {
				return fmt.Errorf("publication refused: %w", err)
			}
			if err != nil {
				return fmt.Errorf("publication unresolved (prior phase %s, draft %s): %w", receipt.Phase, receipt.URL, err)
			}
			if err := json.NewEncoder(cmd.OutOrStdout()).Encode(receipt); err != nil {
				return fmt.Errorf("publication receipt: %w", err)
			}
			return nil
		},
	}
	cmd.Flags().StringArrayVar(&files, "grant", nil, "Owner-approved publication grant JSON")
	return cmd
}
