package candidate

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// Projection binds a standalone CLI fixture to its original package and adapter.
type Projection struct {
	Source        string   `json:"source"`
	Package       string   `json:"package"`
	AdapterSHA256 string   `json:"adapter_sha256"`
	Base          string   `json:"base"`
	Files         []string `json:"files"`
}

var packagePath = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_-]*(/[a-zA-Z0-9][a-zA-Z0-9_-]*)*$`)

// ProjectPackage exports a pinned leaf package plus its root module and a caller-supplied CLI.
func ProjectPackage(ctx context.Context, repo, base, pkg, adapter, dir string) (Projection, error) {
	var p Projection
	if !packagePath.MatchString(pkg) || len(pkg) > 97 || !valid(adapter) || !filepath.IsAbs(dir) || filepath.Clean(dir) != dir {
		return p, errors.New("expected leaf package, Go adapter and absolute output directory")
	}
	if err := outside(repo, dir); err != nil {
		return p, err
	}
	files, err := repository(repo).packageFiles(ctx, base, pkg, adapter)
	if err != nil {
		return p, err
	}
	p = Projection{
		Source:        base,
		Package:       pkg,
		AdapterSHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(adapter))),
		Files:         slices.Sorted(maps.Keys(files)),
	}
	if err := p.commit(ctx, dir, files); err != nil {
		return Projection{}, err
	}
	return p, nil
}

func (p *Projection) commit(ctx context.Context, dir string, files map[string]string) error {
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("create projection: %w", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, p.Package), 0o700); err != nil {
		return fmt.Errorf("create package: %w", err)
	}
	dst := repository(dir)
	if _, err := dst.git(ctx, "", "init", "--template="); err != nil {
		return err
	}
	for _, name := range p.Files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(files[name]), 0o600); err != nil {
			return fmt.Errorf("write projection: %w", err)
		}
	}
	if _, err := dst.git(ctx, "", "add", "--all"); err != nil {
		return err
	}
	msg := fmt.Sprintf("Project %s at %s with adapter %s", p.Package, p.Source, p.AdapterSHA256)
	if _, err := dst.git(ctx, "", "commit", "-qm", msg); err != nil {
		return err
	}
	id, err := dst.git(ctx, "", "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	id = strings.TrimSpace(id)
	_, pinned, err := PinnedFiles(ctx, dir, id)
	if err != nil || !maps.Equal(files, pinned) {
		return errors.New("projected source mismatch")
	}
	p.Base = id
	return nil
}

func (r repository) packageFiles(ctx context.Context, base, pkg, adapter string) (map[string]string, error) {
	if !regexp.MustCompile("^[a-f0-9]{40}([a-f0-9]{24})?$").MatchString(base) {
		return nil, errors.New("expected full base commit ID")
	}
	if prefix, err := r.git(ctx, "", "rev-parse", "--show-prefix"); err != nil || strings.TrimSpace(prefix) != "" {
		return nil, errors.New("run from repository root")
	}
	if kind, err := r.git(ctx, "", "cat-file", "-t", base); err != nil || kind != "commit\n" {
		return nil, errors.New("base is not a commit")
	}
	module, err := r.git(ctx, "", "ls-tree", base, "--", "go.mod")
	if err != nil || !fileEntry.MatchString(strings.TrimSuffix(module, "\n")) {
		return nil, errors.New("expected regular root go.mod")
	}
	s := snapshot{files: map[string]string{"main.go": adapter}}
	reader := treeReader{repo: r, left: (4 << 20) - len(adapter), seen: map[string]bool{}}
	if err := reader.readEntry(ctx, &s, strings.TrimSuffix(module, "\n"), ""); err != nil {
		return nil, err
	}
	tree := base + ":" + pkg
	if _, err := r.object(ctx, "tree", tree, 64<<10); err != nil {
		return nil, err
	}
	entries, err := r.git(ctx, "", "ls-tree", "-z", tree)
	if err != nil {
		return nil, err
	}
	for line := range strings.SplitSeq(strings.TrimSuffix(entries, "\x00"), "\x00") {
		if !fileEntry.MatchString(line) {
			return nil, errors.New("select a leaf directory containing only regular Go files")
		}
		if err := reader.readEntry(ctx, &s, line, pkg+"/"); err != nil {
			return nil, err
		}
	}
	return s.files, nil
}
