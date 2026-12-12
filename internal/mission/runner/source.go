package runner

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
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

func readGit(ctx context.Context, repo string, limit int, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, "git", args...) //nolint:gosec // Read-only Git operations on validated object IDs.
	cmd.Dir = repo
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_NO_REPLACE_OBJECTS=1", "GIT_NO_LAZY_FETCH=1"}
	out := bounded{limit: limit}
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("read pinned %s: %w", args[0], err)
	}
	return out.buf.Bytes(), nil
}

func source(ctx context.Context, repo, commit string) (treeID string, contents []byte, err error) {
	if ok, _ := regexp.MatchString("^[a-f0-9]{40}([a-f0-9]{24})?$", commit); !ok {
		return "", nil, errors.New("full commit ID required")
	}
	id, err := readGit(ctx, repo, 256, "rev-parse", "--verify", commit+"^{commit}")
	if err != nil || strings.TrimSpace(string(id)) != commit {
		return "", nil, fmt.Errorf("invalid commit %q", commit)
	}
	tree, err := readGit(ctx, repo, 256, "rev-parse", "--verify", commit+"^{tree}")
	if err != nil {
		return "", nil, err
	}
	listing, err := readGit(ctx, repo, maxOutput, "ls-tree", "-z", commit)
	if err != nil {
		return "", nil, err
	}
	lines := strings.Split(strings.TrimSuffix(string(listing), "\x00"), "\x00")
	if len(lines) > 64 {
		return "", nil, errors.New("too many source entries")
	}
	allowed := regexp.MustCompile(`^100644 blob ([a-f0-9]+)\t(go\.mod|[a-zA-Z0-9_]+\.go)$`)
	files := make([]entry, 0, len(lines))
	left := maxSource
	for _, line := range lines {
		m := allowed.FindStringSubmatch(line)
		if m == nil {
			return "", nil, fmt.Errorf("unsupported source entry %q", line)
		}
		data, err := readGit(ctx, repo, left, "cat-file", "blob", m[1])
		if err != nil {
			return "", nil, err
		}
		files = append(files, entry{m[2], data, 0o600})
		left -= len(data)
	}
	payload, err := archive(files)
	return strings.TrimSpace(string(tree)), payload, err
}
