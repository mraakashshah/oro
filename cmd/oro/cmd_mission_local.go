package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"

	"oro/internal/mission/app"
	"oro/internal/mission/check"
	"oro/internal/mission/policy"
	"oro/internal/mission/wire"

	"github.com/spf13/cobra"
)

func localMission() (app.Local, error) {
	repo, err := os.Getwd()
	if err != nil {
		return app.Local{}, fmt.Errorf("repository: %w", err)
	}
	repo, err = filepath.EvalSymlinks(repo)
	if err != nil {
		return app.Local{}, fmt.Errorf("repository: %w", err)
	}
	home, err := resolveOroHome()
	if err != nil {
		return app.Local{}, err
	}
	if !filepath.IsAbs(home) || storageRootInWorktree(home) {
		return app.Local{}, errors.New("ORO_HOME must be absolute and outside any worktree")
	}
	if err := os.MkdirAll(home, 0o700); err != nil {
		return app.Local{}, fmt.Errorf("state directory: %w", err)
	}
	paths, err := ResolveStoragePaths(home)
	if err != nil {
		return app.Local{}, err
	}
	root := paths.OroHome
	for _, component := range []string{"missions", "v1", computePathHash(repo)} {
		root = filepath.Join(root, component)
		info, err := os.Lstat(root)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !info.IsDir() || info.Mode().Perm()&0o077 != 0 {
			return app.Local{}, errors.New("expected private mission state directory")
		}
	}
	return app.Local{Repo: repo, Root: root}, nil
}

func missionResponse(cmd *cobra.Command, s app.Snapshot, err error) error {
	if err != nil {
		return err
	}
	return writeMission(cmd, s, nil)
}

func writeMission(cmd *cobra.Command, s app.Snapshot, r *app.Publication) error {
	findings := missionFindings(s)
	s.Plan.Suite.Checks = nil
	s.Plan.Cohort = nil
	if err := json.NewEncoder(cmd.OutOrStdout()).Encode(struct {
		app.Snapshot
		Delivery *app.Publication  `json:"delivery,omitempty"`
		Findings map[string]string `json:"findings,omitempty"`
	}{s, r, findings}); err != nil {
		return fmt.Errorf("mission response: %w", err)
	}
	return nil
}

func newBuildCmd() *cobra.Command {
	var p app.Plan
	var file, cohort, revise, digest string
	var revision int
	var generate bool
	cmd := &cobra.Command{
		Use: "build OBJECTIVE", Short: "Reproduce a Go CLI issue before checking a proposed commit", Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if cmd.Flags().Changed("revise") || cmd.Flags().Changed("revision") || cmd.Flags().Changed("digest") {
				if revise == "" || digest == "" || revision < 1 {
					return errors.New("provide --revise ID --revision N --digest HEX together")
				}
			}
			oid := regexp.MustCompile("^[0-9a-f]{40}([0-9a-f]{24})?$")
			if err := missionGeneration(&p, generate, cohort); err != nil {
				return err
			}
			if !oid.MatchString(p.Base) || (p.Route == nil && !oid.MatchString(p.Candidate)) || p.Image == "" || p.Context == "" || file == "" {
				return errors.New("supply --base and --candidate full commit IDs, --checks, --context and --image")
			}
			data, err := readReplayCase(file)
			if err != nil {
				return err
			}
			p.Suite, err = check.Parse(data)
			if err != nil {
				return fmt.Errorf("invalid checks: %w", err)
			}
			p.Objective = args[0]
			l, err := localMission()
			if err != nil {
				return err
			}
			var s app.Snapshot
			if revise != "" {
				s, err = l.Revise(cmd.Context(), revise, revision, digest, p)
			} else {
				s, err = l.Propose(cmd.Context(), p)
			}
			return missionResponse(cmd, s, err)
		},
	}
	f := cmd.Flags()
	f.StringVar(&revise, "revise", "", "Supersede this local mission before publication")
	f.IntVar(&revision, "revision", 0, "Current revision to supersede")
	f.StringVar(&digest, "digest", "", "Current proposal digest to supersede")
	f.StringSliceVar(&p.Files, "generate-files", nil, "After approval, share and edit only these comma-separated Go paths")
	f.StringVar(&cohort, "cohort", "", "Frozen owner-reviewed paired route evaluation JSON")
	f.StringVar(&p.Risk, "risk", "", "Generation risk (ordinary or high). High requires independent families")
	f.BoolVar(&p.Repair, "repair", false, "Authorize one fresh author session after confirmed behavior failure")
	f.BoolVar(&generate, "generate-main", false, "After approval, send objective and main.go to Claude for ordinary Go CLI fixes and independent review")
	f.StringVar(&p.Base, "base", "", "Full base commit ID")
	f.StringVar(&p.Candidate, "candidate", "", "Full proposed commit ID")
	f.StringVar(&p.Context, "context", "", "Trusted local Docker context")
	f.StringVar(&p.Image, "image", "", "Local Go Alpine image ID including sha256 prefix")
	f.StringVar(&file, "checks", "", "Path to owner-approved behavior checks")
	return cmd
}

func missionAction(action, short string) *cobra.Command {
	var revision int
	var digest string
	cmd := &cobra.Command{
		Use: action + " ID", Short: short, Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			l, err := localMission()
			if err != nil {
				return err
			}
			s, err := l.Apply(cmd.Context(), args[0], action, revision, digest)
			if err == nil && (action == "status" || action == "inspect" || action == "cancel") {
				r, readErr := l.Publication(cmd.Context(), s)
				if readErr != nil {
					return fmt.Errorf("read delivery: %w", readErr)
				}
				return writeMission(cmd, s, r)
			}
			return missionResponse(cmd, s, err)
		},
	}
	if action == "approve" {
		cmd.Flags().IntVar(&revision, "revision", 0, "Reviewed proposal revision")
		cmd.Flags().StringVar(&digest, "digest", "", "Reviewed proposal digest")
	}
	return cmd
}

func missionGeneration(p *app.Plan, main bool, cohort string) error {
	files := len(p.Files) > 0
	if main && files || (main || files) == (p.Candidate != "") {
		return errors.New("choose exactly one of --generate-main, --generate-files or --candidate")
	}
	if !main && !files {
		if p.Repair || cohort != "" || p.Risk != "" {
			return errors.New("model settings require generation")
		}
		return nil
	}
	p.Route = &policy.Route{}
	if cohort == "" {
		return nil
	}
	data, err := readReplayCase(cohort)
	if err != nil {
		return err
	}
	if err := wire.Validate[policy.Cohort](data); err != nil {
		return fmt.Errorf("invalid cohort: %w", err)
	}
	if err := json.Unmarshal(data, &p.Cohort); err != nil {
		return fmt.Errorf("decode cohort: %w", err)
	}
	return nil
}

func missionFindings(s app.Snapshot) map[string]string {
	if s.After == nil || len(s.After.Failures) == 0 {
		return nil
	}
	findings := map[string]string{}
	for _, id := range s.After.Failures {
		got, ok := s.After.Results[id]
		if !ok {
			continue
		}
		for _, p := range s.Plan.Suite.Checks {
			if p.ID != id {
				continue
			}
			switch {
			case got == s.Before.Results[id]:
				findings[id] = "unchanged_behavior"
			case got.Exit != p.Want.Exit:
				findings[id] = "unexpected_exit"
			default:
				findings[id] = "output_mismatch"
			}
		}
	}
	return findings
}
