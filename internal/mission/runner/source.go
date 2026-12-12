package runner

import (
	"archive/tar"
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"

	"oro/internal/mission/candidate"
)

const (
	maxSource = 4 << 20
	maxBinary = 32 << 20
	maxOutput = 64 << 10
)

type entry struct {
	name string
	data []byte
	mode int64
}

func archive(files []entry) ([]byte, error) {
	var buf bytes.Buffer
	w := tar.NewWriter(&buf)
	for _, f := range files {
		if err := w.WriteHeader(&tar.Header{Name: f.name, Size: int64(len(f.data)), Mode: f.mode}); err != nil {
			return nil, fmt.Errorf("archive header: %w", err)
		}
		if _, err := w.Write(f.data); err != nil {
			return nil, fmt.Errorf("archive data: %w", err)
		}
	}
	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("archive close: %w", err)
	}
	return buf.Bytes(), nil
}

func source(ctx context.Context, repo, commit string) (treeID string, contents []byte, err error) {
	tree, pinned, err := candidate.PinnedFiles(ctx, repo, commit)
	if err != nil {
		return "", nil, fmt.Errorf("read pinned source: %w", err)
	}
	files := make([]entry, 0, len(pinned))
	for _, name := range slices.Sorted(maps.Keys(pinned)) {
		files = append(files, entry{name, []byte(pinned[name]), 0o600})
	}
	payload, err := archive(files)
	return tree, payload, err
}
