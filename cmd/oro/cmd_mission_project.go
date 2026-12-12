package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	"oro/internal/mission/candidate"

	"github.com/spf13/cobra"
)

func newMissionProjectCmd() *cobra.Command {
	var bases, packages, adapters, outputs []string
	cmd := &cobra.Command{Use: "project-go --base COMMIT --package DIR --adapter FILE --output ABSOLUTE_DIR", Short: "Create a standalone Go package mission outside the source repository", Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if len(bases) != 1 || len(packages) != 1 || len(adapters) != 1 || len(outputs) != 1 {
			return errors.New("supply exactly one base, package, adapter and output")
		}
		data, err := readReplayCase(adapters[0])
		if err != nil {
			return err
		}
		repo, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("repository: %w", err)
		}
		report, err := candidate.ProjectPackage(cmd.Context(), repo, bases[0], packages[0], string(data), outputs[0])
		if err != nil {
			return fmt.Errorf("project-go: %w", err)
		}
		if err := json.NewEncoder(cmd.OutOrStdout()).Encode(report); err != nil {
			return fmt.Errorf("write projection: %w", err)
		}
		return nil
	}}
	cmd.Flags().StringArrayVar(&bases, "base", nil, "Full source commit")
	cmd.Flags().StringArrayVar(&packages, "package", nil, "Leaf directory relative to the module root")
	cmd.Flags().StringArrayVar(&adapters, "adapter", nil, "Trusted local Go CLI source to install as main.go")
	cmd.Flags().StringArrayVar(&outputs, "output", nil, "New absolute directory for the private Git repository")
	return cmd
}
