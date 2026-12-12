package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"oro/internal/mission/policy"

	"golang.org/x/sys/unix"
)

func readReplayCase(path string) ([]byte, error) {
	f, err := os.OpenFile(path, os.O_RDONLY|unix.O_NONBLOCK|unix.O_NOFOLLOW|unix.O_NOCTTY, 0) // #nosec G304 -- Caller selects the input. Read only a bounded regular file on the opened descriptor.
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
