// Package candidate creates private, proposals from pinned Git objects.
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

const maxFile = 32 << 10

type snapshot struct {
	commit, root string
	trees        []string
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
	root, err := r.git(ctx, "", "rev-parse", "--verify", base+"^{tree}")
	if err != nil {
		return s, err
	}
	s.root = strings.TrimSpace(root)
	s.files = map[string]string{}
	scope := treeReader{repo: r, left: 4 << 20, seen: map[string]bool{}}
	if err := scope.walk(ctx, &s, s.root, ""); err != nil {
		return s, err
	}
	if s.files["go.mod"] == "" {
		return s, errors.New("missing root go.mod")
	}
	return s, nil
}

type treeReader struct {
	repo repository
	left int
	seen map[string]bool
}

var (
	directoryEntry = regexp.MustCompile(`^040000 tree ([a-f0-9]+)\t([a-zA-Z0-9][a-zA-Z0-9_-]*)$`)
	fileEntry      = regexp.MustCompile(`^100644 blob ([a-f0-9]+)\t(go\.mod|[a-zA-Z0-9_]+\.go)$`)
)

func (r *treeReader) walk(ctx context.Context, s *snapshot, id, prefix string) error {
	if len(s.trees) >= 64 {
		return errors.New("too many source directories")
	}
	tree, err := r.repo.object(ctx, "tree", id, 64<<10)
	if err != nil {
		return err
	}
	s.trees = append(s.trees, tree)
	listing, err := r.repo.git(ctx, "", "ls-tree", "-z", id)
	if err != nil {
		return err
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(listing, "\x00"), "\x00") {
		if err := r.readEntry(ctx, s, line, prefix); err != nil {
			return err
		}
	}
	return nil
}

func (r *treeReader) readEntry(ctx context.Context, s *snapshot, line, prefix string) error {
	folder := directoryEntry.FindStringSubmatch(line)
	m := folder
	if folder == nil {
		m = fileEntry.FindStringSubmatch(line)
	}
	if m == nil {
		return errors.New("unsupported source entry")
	}
	path := prefix + m[2]
	key := strings.ToLower(path)
	if len(path) > 100 || r.seen[key] || (m[2] == "go.mod" && prefix != "") {
		return errors.New("ambiguous or unsupported source entry")
	}
	r.seen[key] = true
	if folder != nil {
		return r.walk(ctx, s, m[1], path+"/")
	}
	if len(s.files) >= 64 {
		return errors.New("too many source files")
	}
	body, err := r.repo.object(ctx, "blob", m[1], r.left)
	if err != nil {
		return err
	}
	s.files[path] = body
	r.left -= len(body)
	return nil
}

// PinnedFiles returns all sandbox inputs and the immutable tree identity.
func PinnedFiles(ctx context.Context, repo, base string) (tree string, files map[string]string, err error) {
	s, err := repository(repo).load(ctx, base)
	if err != nil {
		return "", nil, err
	}
	return s.root, s.files, nil
}

func (s snapshot) editable(name string) bool {
	return strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") && valid(s.files[name])
}

// OriginalFiles reads only approved, existing implementation files for model context.
func OriginalFiles(ctx context.Context, repo, base string, names []string) (map[string]string, error) {
	if len(names) == 0 || len(names) > 64 {
		return nil, errors.New("expected 1-64 approved source paths")
	}
	s, err := repository(repo).load(ctx, base)
	if err != nil {
		return nil, err
	}
	selected := make(map[string]string, len(names))
	for _, name := range names {
		if !s.editable(name) || selected[name] != "" {
			return nil, errors.New("invalid, missing or duplicate implementation file")
		}
		selected[name] = s.files[name]
	}
	return selected, nil
}

func valid(source string) bool {
	return source != "" && len(source) <= maxFile && utf8.ValidString(source) && !strings.ContainsRune(source, 0)
}

// Original reads the approved main.go without consulting the index or working copy.
func Original(ctx context.Context, repo, base string) (string, error) {
	files, err := OriginalFiles(ctx, repo, base, []string{"main.go"})
	return files["main.go"], err
}

// Seal creates a private single-file candidate.
func Seal(ctx context.Context, repo, base, dir, source string) (string, error) {
	return SealFiles(ctx, repo, base, dir, map[string]string{"main.go": source})
}

// SealFiles commits the supplied replacements together as a direct child of base.
func SealFiles(ctx context.Context, repo, base, dir string, changes map[string]string) (string, error) {
	if !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return "", errors.New("invalid destination")
	}
	s, err := repository(repo).load(ctx, base)
	if err != nil {
		return "", err
	}
	changed := false
	for name, source := range changes {
		if !s.editable(name) || !valid(source) {
			return "", errors.New("invalid file replacement")
		}
		changed = changed || s.files[name] != source
	}
	if !changed {
		return "", errors.New("proposal did not change any file")
	}
	return s.seal(ctx, repo, base, dir, changes)
}

func (s snapshot) seal(ctx context.Context, repo, base, dir string, changes map[string]string) (string, error) {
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
	for name, source := range changes {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(source), 0o600); err != nil {
			return "", fmt.Errorf("write candidate: %w", err)
		}
		if _, err := dst.git(ctx, "", "add", "--", name); err != nil {
			return "", err
		}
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
	for _, tree := range s.trees {
		if _, err := r.git(ctx, tree, "hash-object", "-w", "-t", "tree", "--stdin"); err != nil {
			return err
		}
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
