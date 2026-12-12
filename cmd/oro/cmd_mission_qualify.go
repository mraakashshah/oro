package main

import (
	"encoding/json"
	"errors"
	"fmt"

	"oro/internal/mission/qualification"

	"github.com/spf13/cobra"
)

func newMissionQualifyCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "qualify", Short: "Freeze or assess paired autonomous engineer evidence"}
	cmd.AddCommand(qualificationAction("freeze"), qualificationAction("assess"))
	return cmd
}

func qualificationAction(action string) *cobra.Command {
	var manifest, results, digest []string
	cmd := &cobra.Command{Use: action, Args: cobra.NoArgs, RunE: func(cmd *cobra.Command, _ []string) error {
		if len(manifest) != 1 {
			return errors.New("expected one --manifest")
		}
		data, err := readReplayCase(manifest[0])
		if err != nil {
			return err
		}
		enc := json.NewEncoder(cmd.OutOrStdout())
		if action == "freeze" {
			f, err := qualification.Freeze(data)
			if err != nil {
				return fmt.Errorf("freeze: %w", err)
			}
			if err := enc.Encode(f); err != nil {
				return fmt.Errorf("write commitment: %w", err)
			}
			return nil
		}
		return assessQualification(enc, data, results, digest)
	}}
	cmd.Flags().StringArrayVar(&manifest, "manifest", nil, "Frozen issue manifest JSON")
	if action == "assess" {
		cmd.Flags().StringArrayVar(&results, "results", nil, "Independent assessment results JSON")
		cmd.Flags().StringArrayVar(&digest, "digest", nil, "Previously recorded manifest SHA-256")
	}
	return cmd
}

func assessQualification(enc *json.Encoder, data []byte, results, digest []string) error {
	if len(results) != 1 || len(digest) != 1 {
		return errors.New("expected one --results and one --digest")
	}
	evidence, err := readReplayCase(results[0])
	if err != nil {
		return err
	}
	report, err := qualification.Assess(data, evidence, digest[0])
	if err != nil {
		return fmt.Errorf("assessment: %w", err)
	}
	if err := enc.Encode(report); err != nil {
		return fmt.Errorf("write assessment: %w", err)
	}
	if !report.MeetsThresholds {
		return errors.New("release thresholds unmet")
	}
	return nil
}
