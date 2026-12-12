package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"oro/internal/mission/policy"

	"golang.org/x/sys/unix"
)

func readReplayCase(path string) ([]byte, error) {
	if path == "-" || filepath.Base(path) == "." {
		return nil, errors.New("case_io: expected local path")
	}
	root, err := os.OpenRoot(filepath.Dir(path))
	if err != nil {
		return nil, fmt.Errorf("case_io: %w", err)
	}
	defer root.Close()
	f, err := root.OpenFile(filepath.Base(path), os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_NOCTTY, 0)
	if err != nil {
		return nil, fmt.Errorf("case_io: %w", err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("case_io: %w", err)
	}
	if !info.Mode().IsRegular() {
		return nil, errors.New("case_io: expected regular file")
	}
	data, err := io.ReadAll(io.LimitReader(f, policy.MaxCaseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("case_io: %w", err)
	}
	if len(data) > policy.MaxCaseBytes {
		return nil, errors.New("invalid_case: file too large")
	}
	return data, nil
}
