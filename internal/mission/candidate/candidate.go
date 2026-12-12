// Package candidate creates private, single-file proposals from pinned Git objects.
package candidate

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

const maxMain = 32 << 10

type snapshot struct {
	commit, tree string
	files        map[string]string
}

type repository string

func (r repository) git(ctx context.Context, input string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, "git", append([]string{"-c", "core.hooksPath=/dev/null", "-c", "core.fsmonitor=false"}, args...)...) //nolint:gosec // Fixed Git operations with source bytes passed through stdin.
	cmd.Dir = string(r)
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1", "GIT_NO_REPLACE_OBJECTS=1", "GIT_ALLOW_PROTOCOL=", "GIT_NO_LAZY_FETCH=1", "GIT_AUTHOR_NAME=Oro", "GIT_AUTHOR_EMAIL=mission@localhost", "GIT_COMMITTER_NAME=Oro", "GIT_COMMITTER_EMAIL=mission@localhost"}
	cmd.Stdin = strings.NewReader(input)
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("candidate git %s: %w", args[0], err)
	}
	return string(out), nil
}

func (r repository) object(ctx context.Context, kind, id string, limit int) (string, error) {
	size, err := r.git(ctx, "", "cat-file", "-s", id)
	var n int
	if _, parseErr := fmt.Sscan(size, &n); err != nil || parseErr != nil || n < 0 || n > limit {
		return "", fmt.Errorf("invalid or oversized %s object", kind)
	}
	return r.git(ctx, "", "cat-file", kind, id)
}

func (r repository) load(ctx context.Context, base string) (snapshot, error) {
	var s snapshot
	if !regexp.MustCompile("^[a-f0-9]{40}([a-f0-9]{24})?$").MatchString(base) {
		return s, errors.New("expected full base commit ID")
	}
	kind, err := r.git(ctx, "", "cat-file", "-t", base)
	if err != nil || kind != "commit\n" {
		return s, errors.New("base is not a commit")
	}
	s.commit, err = r.object(ctx, "commit", base, 1<<20)
	if err != nil {
		return s, err
	}
	s.tree, err = r.object(ctx, "tree", base+"^{tree}", 64<<10)
	if err != nil {
		return s, err
	}
	listing, err := r.git(ctx, "", "ls-tree", "-z", base)
	if err != nil {
		return s, err
	}
	s.files = map[string]string{}
	left := 4 << 20
	allowed := regexp.MustCompile(`^100644 blob ([a-f0-9]+)\t(go\.mod|[a-zA-Z0-9_]+\.go)$`)
	for entry := range strings.SplitSeq(strings.TrimSuffix(listing, "\x00"), "\x00") {
		m := allowed.FindStringSubmatch(entry)
		if m == nil || len(s.files) >= 64 {
			return s, errors.New("unsupported source tree")
		}
		limit := left
		if m[2] == "main.go" {
			limit = min(limit, maxMain)
		}
		data, err := r.object(ctx, "blob", m[1], limit)
		if err != nil {
			return s, err
		}
		s.files[m[2]] = data
		left -= len(data)
	}
	if !valid(s.files["main.go"]) || s.files["go.mod"] == "" {
		return s, errors.New("expected a root main.go and go.mod")
	}
	return s, nil
}

func valid(source string) bool {
	return source != "" && len(source) <= maxMain && utf8.ValidString(source) && !strings.ContainsRune(source, 0)
}

// Original reads the approved main.go without consulting the index or working copy.
func Original(ctx context.Context, repo, base string) (string, error) {
	s, err := repository(repo).load(ctx, base)
	if err != nil {
		return "", err
	}
	return s.files["main.go"], nil
}

// Seal copies only the base snapshot and creates a direct child in a new private repository.
func Seal(ctx context.Context, repo, base, dir, source string) (string, error) {
	if !valid(source) || !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return "", errors.New("invalid proposal source or destination")
	}
	s, err := repository(repo).load(ctx, base)
	if err != nil {
		return "", err
	}
	if source == s.files["main.go"] {
		return "", errors.New("proposal did not change main.go")
	}
	if err := outside(repo, dir); err != nil {
		return "", err
	}
	if err := os.Mkdir(dir, 0o700); err != nil {
		return "", fmt.Errorf("create candidate: %w", err)
	}
	dst := repository(dir)
	format := "sha1"
	if len(base) == 64 {
		format = "sha256"
	}
	if _, err := dst.git(ctx, "", "init", "--template=", "--object-format="+format); err != nil {
		return "", err
	}
	if err := dst.copyBase(ctx, base, s); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte(source), 0o600); err != nil {
		return "", fmt.Errorf("write candidate: %w", err)
	}
	if _, err := dst.git(ctx, "", "add", "--", "main.go"); err != nil {
		return "", err
	}
	if _, err := dst.git(ctx, "", "commit", "-qm", "Apply mission proposal"); err != nil {
		return "", err
	}
	id, err := dst.git(ctx, "", "rev-parse", "HEAD")
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(id), nil
}

func (r repository) copyBase(ctx context.Context, base string, s snapshot) error {
	for _, blob := range s.files {
		if _, err := r.git(ctx, blob, "hash-object", "-w", "--stdin"); err != nil {
			return err
		}
	}
	if _, err := r.git(ctx, s.tree, "hash-object", "-w", "-t", "tree", "--stdin"); err != nil {
		return err
	}
	id, err := r.git(ctx, s.commit, "hash-object", "-w", "-t", "commit", "--stdin")
	if err != nil || strings.TrimSpace(id) != base {
		return errors.New("base identity mismatch")
	}
	if err := os.WriteFile(filepath.Join(string(r), ".git", "shallow"), []byte(base+"\n"), 0o600); err != nil {
		return fmt.Errorf("pin history: %w", err)
	}
	if _, err := r.git(ctx, "", "update-ref", "HEAD", base); err != nil {
		return err
	}
	_, err = r.git(ctx, "", "read-tree", "-u", "--reset", base)
	return err
}

func outside(repo, dir string) error {
	root, err := os.Stat(repo)
	if err != nil {
		return fmt.Errorf("stat repository: %w", err)
	}
	path, err := filepath.EvalSymlinks(filepath.Dir(dir))
	if err != nil {
		return fmt.Errorf("resolve destination: %w", err)
	}
	for {
		info, err := os.Stat(path)
		if err != nil {
			return fmt.Errorf("stat destination: %w", err)
		}
		if os.SameFile(root, info) {
			return errors.New("candidate cannot be inside the caller repository")
		}
		parent := filepath.Dir(path)
		if path == parent {
			return nil
		}
		path = parent
	}
}
