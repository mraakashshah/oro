package candidate_test

import (
	"os"
	"path/filepath"
	"testing"

	"oro/internal/mission/candidate"
)

func TestProjectPackage(t *testing.T) {
	repo := t.TempDir()
	git(t, repo, "init", "--template=")
	if err := os.MkdirAll(filepath.Join(repo, "internal/demo"), 0o700); err != nil {
		t.Fatal(err)
	}
	write(t, repo, "go.mod", "module demo\n")
	write(t, repo, "internal/demo/lib.go", "package demo\nconst A = 1\n")
	write(t, repo, "internal/demo/lib_test.go", "package demo\n")
	write(t, repo, "excluded", "must stay outside")
	base := commit(t, repo)
	write(t, repo, "internal/demo/lib.go", "dirty")
	if _, _, err := candidate.PinnedFiles(t.Context(), repo, base); err == nil {
		t.Fatal("full source policy weakened")
	}
	const adapter = "package main\nfunc main(){}\n"
	dst := filepath.Join(t.TempDir(), "projection")
	p, err := candidate.ProjectPackage(t.Context(), repo, base, "internal/demo", adapter, dst)
	if err != nil {
		t.Fatal(err)
	}
	_, files, err := candidate.PinnedFiles(t.Context(), dst, p.Base)
	if err != nil || len(files) != 4 || files["main.go"] != adapter || files["internal/demo/lib.go"] != "package demo\nconst A = 1\n" || p.Source != base || len(p.AdapterSHA256) != 64 || len(p.Files) != 4 {
		t.Fatal(p, files, err)
	}
	if git(t, dst, "status", "--porcelain") != "" || git(t, repo, "status", "--porcelain") != " M internal/demo/lib.go" {
		t.Fatal("checkout changed")
	}
	for _, tc := range []struct{ rev, pkg, out string }{
		{base, "../demo", dst + "2"}, {base, "internal/demo", dst}, {base, "internal/demo", filepath.Join(repo, "inside")}, {"HEAD", "internal/demo", dst + "3"},
	} {
		if _, err := candidate.ProjectPackage(t.Context(), repo, tc.rev, tc.pkg, adapter, tc.out); err == nil {
			t.Fatal(tc)
		}
	}
	if err := os.Symlink("../../excluded", filepath.Join(repo, "internal/demo/link.go")); err != nil {
		t.Fatal(err)
	}
	if _, err := candidate.ProjectPackage(t.Context(), repo, commit(t, repo), "internal/demo", adapter, dst+"4"); err == nil {
		t.Fatal("projected symlink")
	}
}
